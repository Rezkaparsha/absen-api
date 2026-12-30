package main // Package utama yang menjadi titik awal saat aplikasi Go dijalankan

import (
	"log" // Paket bawaan Go untuk menampilkan log/pesan di terminal
	"os"  // Paket bawaan Go untuk membaca environment variable (dari .env / sistem)

	"absen-api/config"      // Mengimpor folder config (koneksi DB, seed admin, auto clock-out)
	"absen-api/handlers"    // Mengimpor folder handlers (logika tiap endpoint API)
	"absen-api/middlewares" // Mengimpor folder middlewares (satpam JWT dan pengecekan role Admin)

	"github.com/gin-gonic/gin" // Framework web HTTP (Gin) untuk membuat rute API
	"github.com/joho/godotenv" // Library untuk membaca isi file .env ke environment sistem
)

func main() { // Fungsi pertama yang otomatis dieksekusi saat mengetik "go run ."
	// 1. Baca isi file .env (konfigurasi DB, JWT, akun admin awal, URL libur)
	if err := godotenv.Load(); err != nil { // Coba muat file .env; jika gagal, err tidak nil
		log.Println("Info: file .env tidak ditemukan, memakai environment sistem") // Cetak info saja (server tetap lanjut jalan)
	}

	// 2. Sambungkan ke MySQL Laragon & jalankan AutoMigrate (buat/perbarui kolom tabel)
	config.ConnectDatabase() // Membuka koneksi GORM ke MySQL dan memperbarui struktur tabel

	// 3. Pastikan akun Admin pertama tersedia berdasarkan isi .env
	config.SeedAdmin() // Jika belum ada user dengan role='admin', otomatis dibuat dari ADMIN_* di .env

	// 4. Aktifkan penjadwal auto clock-out otomatis setiap jam 17:00
	config.StartAutoClockOut() // Menjalankan goroutine pengecekan setiap 1 menit di latar belakang

	// 5. Siapkan router Gin (beserta Logger dan Recovery bawaan)
	r := gin.Default() // Membuat instance server Gin

	// 6. Rute publik (DIUBAH: /register dihapus agar user tidak bisa daftar mandiri)
	r.POST("/login", handlers.Login) // Satu-satunya endpoint publik untuk login dan mendapatkan token JWT

	// 7. BARU: Grup rute /me untuk profil pribadi & ganti password sendiri (user maupun admin)
	me := r.Group("/me")                 // Mengelompokkan semua endpoint berawalan "/me"
	me.Use(middlewares.AuthMiddleware()) // Wajib membawa token JWT yang valid & akun aktif
	{
		me.GET("", handlers.GetMe)                   // Melihat profil terbaru dan role akun yang sedang login
		me.PUT("/password", handlers.ChangePassword) // Mengganti password akun milik sendiri
	}

	// 8. Grup rute /absen yang wajib membawa token JWT (dijaga AuthMiddleware)
	absen := r.Group("/absen")              // Mengelompokkan semua endpoint berawalan "/absen"
	absen.Use(middlewares.AuthMiddleware()) // Memasang satpam JWT di depan seluruh rute grup /absen
	{
		absen.GET("", middlewares.AdminOnly(), handlers.GetAbsen) // Hanya admin yang boleh lihat semua data absen (user biasa pakai /absen/saya)
		absen.GET("/saya", handlers.GetMyAbsen)               // Mengambil riwayat absen milik user yang sedang login
		absen.GET("/status-harian", handlers.CekStatusHarian) // Mengecek apakah hari ini libur / ada hari kerja bolong
		absen.POST("/clock-in", handlers.ClockIn)             // Absen masuk
		absen.POST("/clock-out", handlers.ClockOut)           // Absen pulang
		absen.POST("", handlers.CreateAbsen)                  // Tambah data absen manual
		absen.PUT("/:id", handlers.UpdateAbsen)               // Ubah data absen berdasarkan ID
		absen.DELETE("/:id", handlers.DeleteAbsen)            // Hapus data absen berdasarkan ID
		absen.POST("/:id/foto", handlers.UploadFotoSelfie)    // Simpan foto selfie bukti absen
		absen.POST("/izin", handlers.CreateIzin)              // Catat izin/sakit untuk menutup hari bolong
		absen.GET("/rekap", handlers.GetRekapBulanan)         // Rekap bulanan milik user yang login
	}

	// 9. Grup rute /holidays (DIUBAH: tambah & hapus dikunci khusus admin)
	holidays := r.Group("/holidays")           // Mengelompokkan semua endpoint berawalan "/holidays"
	holidays.Use(middlewares.AuthMiddleware()) // Semua rute /holidays wajib membawa token JWT
	{
		holidays.GET("", handlers.GetHolidays)                                   // User biasa & admin sama-sama boleh melihat daftar hari libur
		holidays.POST("", middlewares.AdminOnly(), handlers.CreateHoliday)       // Hanya role "admin" yang boleh menambah hari libur
		holidays.DELETE("/:id", middlewares.AdminOnly(), handlers.DeleteHoliday) // Hanya role "admin" yang boleh menghapus hari libur
		holidays.POST("/sync", middlewares.AdminOnly(), handlers.SyncHolidays) // Sync hari libur otomatis dari .ics (khusus admin)
	}

	// BARU: Grup rute /admin (wajib login JWT DAN wajib memiliki role "admin")
	admin := r.Group("/admin")                                      // Mengelompokkan semua endpoint berawalan "/admin"
	admin.Use(middlewares.AuthMiddleware(), middlewares.AdminOnly()) // Pasang 2 satpam berurutan: cek JWT aktif, lalu cek role == "admin"
	{
		admin.GET("/users", handlers.GetAdminUsers)          // Lihat daftar semua user aktif (dukung ?q=, ?role=, ?is_active=)
		admin.GET("/users/:id", handlers.GetAdminUserByID)   // Lihat detail 1 user berdasarkan ID
		admin.POST("/users", handlers.CreateAdminUser)       // Daftarkan user baru oleh admin (pengganti /register publik)
		admin.PUT("/users/:id", handlers.UpdateAdminUser)    // Ubah data user, role, status aktif, atau reset password
		admin.DELETE("/users/:id", handlers.DeleteAdminUser) // Hapus user secara soft-delete (data absen lama tetap utuh)
		admin.GET("/absen", handlers.GetAdminAbsen)                // Lihat semua absensi dengan filter & ringkasan
		admin.GET("/absen/export", handlers.ExportAdminAbsenExcel) // Export laporan absensi ke Excel (.xlsx)
	}

	// 10. Sajikan file statis (foto selfie & tampilan frontend dari folder web/)
	r.Static("/uploads", "./uploads")     // Agar foto di folder uploads/ bisa dibuka lewat /uploads/namafile
	r.Static("/assets", "./web/assets")   // Agar file CSS & JS di web/assets/ bisa dimuat browser
	r.StaticFile("/", "./web/index.html") // Agar membuka http://localhost:8080 langsung menampilkan web/index.html

	// 11. Ambil port server dari .env (kalau kosong, gunakan port bawaan 8080)
	port := os.Getenv("APP_PORT") // Membaca nilai APP_PORT dari .env
	if port == "" {               // Jika APP_PORT belum diisi
		port = "8080" // Gunakan default port 8080
	}

	// 12. Jalankan server HTTP
	r.Run(":" + port) // Mulai mendengarkan request di port tersebut (misal ":8080")
}