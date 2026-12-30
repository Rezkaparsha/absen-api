package handlers // Menandakan file ini berada di folder/package "handlers"

import (
	"errors"   // Dipakai untuk mengecek jenis error dengan errors.Is(...)
	"net/http" // Dipakai untuk kode status HTTP (200, 400, 401, 403, 404, 500)
	"os"       // Dipakai untuk membaca JWT_SECRET dari file .env
	"strings"  // Dipakai untuk merapikan teks email (hapus spasi & huruf kecil)
	"time"     // Dipakai untuk mengatur waktu terbit dan masa berlaku token JWT

	"absen-api/config" // Mengakses koneksi database config.DB
	"absen-api/models" // Mengakses cetakan struct User

	"github.com/gin-gonic/gin"     // Framework Gin untuk membaca JSON request & mengirim JSON response
	"github.com/golang-jwt/jwt/v5" // Library untuk membuat token JWT
	"golang.org/x/crypto/bcrypt"   // Library untuk mencocokkan dan mengacak password
	"gorm.io/gorm"                 // Dipakai untuk konstanta gorm.ErrRecordNotFound
)

// Struct LoginInput menampung data email dan password yang dikirim saat login
type LoginInput struct {
	Email    string `json:"email"`    // Alamat email akun
	Password string `json:"password"` // Password asli yang diketik pengguna
}

// Struct ChangePasswordInput menampung data yang dikirim saat user mengganti password sendiri
type ChangePasswordInput struct {
	PasswordLama       string `json:"password_lama"`       // Password saat ini (untuk verifikasi pemilik akun)
	PasswordBaru       string `json:"password_baru"`       // Password baru yang diinginkan
	KonfirmasiPassword string `json:"konfirmasi_password"` // Ketik ulang password baru untuk mencegah salah ketik
}

// Login memverifikasi email, password, status aktif, lalu mengembalikan token JWT berisi user_id dan role
func Login(c *gin.Context) {
	var input LoginInput                         // Siapkan wadah untuk menerima JSON login
	if err := c.ShouldBindJSON(&input); err != nil { // Ubah body JSON dari request menjadi struct LoginInput
		c.JSON(http.StatusBadRequest, gin.H{"pesan": "Format data login tidak valid"}) // Tolak jika JSON rusak
		return                                                                         // Hentikan fungsi
	}

	input.Email = strings.ToLower(strings.TrimSpace(input.Email)) // Samakan format email ke huruf kecil & tanpa spasi pinggir
	if input.Email == "" || input.Password == "" {                // Pastikan email dan password keduanya diisi
		c.JSON(http.StatusBadRequest, gin.H{"pesan": "Email dan password wajib diisi"}) // Kirim error 400
		return                                                                          // Hentikan fungsi
	}

	// Cari akun berdasarkan email di database (akun soft-deleted otomatis tidak ketemu)
	var user models.User                                                             // Siapkan wadah hasil query user
	err := config.DB.Where("email = ?", input.Email).First(&user).Error              // Jalankan query SELECT LIMIT 1
	if err != nil {                                                                  // Jika terjadi error saat mencari
		if errors.Is(err, gorm.ErrRecordNotFound) {                                  // Jika email memang tidak terdaftar
			c.JSON(http.StatusUnauthorized, gin.H{"pesan": "Email atau password salah"}) // Pakai pesan umum agar penyerang tidak bisa menebak email terdaftar
			return                                                                       // Hentikan fungsi
		}
		c.JSON(http.StatusInternalServerError, gin.H{"pesan": "Gagal memeriksa akun"}) // Error database lainnya (500)
		return                                                                         // Hentikan fungsi
	}

	// Cocokkan password ketikan user dengan hash bcrypt yang tersimpan di database
	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(input.Password)); err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"pesan": "Email atau password salah"}) // Password tidak cocok -> 401
		return                                                                       // Hentikan fungsi
	}

	// Cek apakah akun masih aktif (dicek SETELAH password benar agar status akun tidak bocor ke sembarang orang)
	if !user.IsActive {
		c.JSON(http.StatusForbidden, gin.H{"pesan": "Akun Anda sedang dinonaktifkan oleh admin"}) // Tolak login -> 403
		return                                                                                   // Hentikan fungsi
	}

	secret := os.Getenv("JWT_SECRET") // Ambil kunci rahasia JWT dari file .env
	if secret == "" {                 // Pastikan kunci rahasia tidak kosong
		c.JSON(http.StatusInternalServerError, gin.H{"pesan": "Konfigurasi JWT_SECRET belum diisi di server"}) // Error 500
		return                                                                                                 // Hentikan fungsi
	}

	now := time.Now() // Ambil waktu sekarang sekali agar konsisten
	// Susun isi data (claims) di dalam token JWT
	claims := jwt.MapClaims{
		"user_id": user.ID,                         // ID pemilik token
		"role":    user.Role,                       // Peran user ("admin" atau "user")
		"iat":     now.Unix(),                      // Issued At: waktu token diterbitkan
		"exp":     now.Add(24 * time.Hour).Unix(),  // Expired: token berlaku selama 24 jam
	}
	tokenObj := jwt.NewWithClaims(jwt.SigningMethodHS256, claims) // Buat objek token menggunakan algoritma HS256
	tokenString, err := tokenObj.SignedString([]byte(secret))     // Tandatangani token dengan kunci rahasia JWT_SECRET
	if err != nil {                                               // Jika gagal membuat string token
		c.JSON(http.StatusInternalServerError, gin.H{"pesan": "Gagal membuat token login"}) // Kirim error 500
		return                                                                              // Hentikan fungsi
	}

	// Kirim token dan data profil user (Password & DeletedAt otomatis disembunyikan oleh tag json:"-")
	c.JSON(http.StatusOK, gin.H{
		"pesan": "Login berhasil", // Pesan sukses
		"token": tokenString,      // Token JWT yang wajib dikirim frontend di header Authorization
		"user":  user,             // Data user (id, nama, email, role, is_active, created_at, updated_at)
	})
}

// GetMe mengembalikan data profil terbaru milik user yang sedang login (GET /me)
func GetMe(c *gin.Context) {
	userIDVal, exists := c.Get("user_id") // Ambil user_id yang dititipkan AuthMiddleware
	if !exists {                          // Jika belum login / middleware tidak terpasang
		c.JSON(http.StatusUnauthorized, gin.H{"pesan": "User belum login"}) // Kirim error 401
		return                                                              // Hentikan fungsi
	}
	userID := userIDVal.(uint) // Ubah nilai interface{} menjadi uint

	var user models.User                                         // Siapkan wadah data profil user
	if err := config.DB.First(&user, userID).Error; err != nil { // Ambil data terbaru dari database
		if errors.Is(err, gorm.ErrRecordNotFound) {              // Jika akun ternyata sudah tidak ada
			c.JSON(http.StatusNotFound, gin.H{"pesan": "Akun tidak ditemukan"}) // Kirim error 404
			return                                                              // Hentikan fungsi
		}
		c.JSON(http.StatusInternalServerError, gin.H{"pesan": "Gagal mengambil profil"}) // Kirim error 500
		return                                                                           // Hentikan fungsi
	}

	c.JSON(http.StatusOK, gin.H{"user": user}) // Kirim profil user (tanpa password)
}

// ChangePassword memungkinkan setiap user (maupun admin) mengganti passwordnya sendiri (PUT /me/password)
func ChangePassword(c *gin.Context) {
	userIDVal, exists := c.Get("user_id") // Ambil user_id milik pengguna yang sedang login
	if !exists {                          // Jika tidak ada sesi login
		c.JSON(http.StatusUnauthorized, gin.H{"pesan": "User belum login"}) // Kirim error 401
		return                                                              // Hentikan fungsi
	}
	userID := userIDVal.(uint) // Konversi menjadi uint

	var input ChangePasswordInput                    // Siapkan wadah JSON input ganti password
	if err := c.ShouldBindJSON(&input); err != nil { // Baca JSON dari body request
		c.JSON(http.StatusBadRequest, gin.H{"pesan": "Format data tidak valid"}) // Kirim error 400
		return                                                                   // Hentikan fungsi
	}

	// Validasi kelengkapan ketiga kolom password (tidak di-trim karena spasi bisa saja bagian dari password)
	if input.PasswordLama == "" || input.PasswordBaru == "" || input.KonfirmasiPassword == "" {
		c.JSON(http.StatusBadRequest, gin.H{"pesan": "Password lama, password baru, dan konfirmasi wajib diisi"}) // Kirim error 400
		return                                                                                                    // Hentikan fungsi
	}
	if len(input.PasswordBaru) < 6 { // Minimal 6 karakter agar tidak terlalu lemah
		c.JSON(http.StatusBadRequest, gin.H{"pesan": "Password baru minimal 6 karakter"}) // Kirim error 400
		return                                                                            // Hentikan fungsi
	}
	if input.PasswordBaru != input.KonfirmasiPassword { // Pastikan ketikan password baru & konfirmasinya sama
		c.JSON(http.StatusBadRequest, gin.H{"pesan": "Konfirmasi password baru tidak cocok"}) // Kirim error 400
		return                                                                                // Hentikan fungsi
	}
	if input.PasswordBaru == input.PasswordLama { // Cegah mengganti ke password yang persis sama
		c.JSON(http.StatusBadRequest, gin.H{"pesan": "Password baru harus berbeda dari password lama"}) // Kirim error 400
		return                                                                                          // Hentikan fungsi
	}

	var user models.User                                         // Siapkan wadah data user dari database
	if err := config.DB.First(&user, userID).Error; err != nil { // Cari akun user yang sedang login
		c.JSON(http.StatusNotFound, gin.H{"pesan": "Akun tidak ditemukan"}) // Kirim error 404
		return                                                              // Hentikan fungsi
	}

	// Verifikasi bahwa password lama yang diketik memang benar
	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(input.PasswordLama)); err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"pesan": "Password lama salah"}) // Tolak jika password lama keliru -> 401
		return                                                                 // Hentikan fungsi
	}

	// Acak (hash) password baru sebelum disimpan ke MySQL
	hashed, err := bcrypt.GenerateFromPassword([]byte(input.PasswordBaru), bcrypt.DefaultCost)
	if err != nil { // Jika proses hash gagal (misal panjang melebihi batas bcrypt 72 byte)
		c.JSON(http.StatusInternalServerError, gin.H{"pesan": "Gagal mengenkripsi password baru"}) // Kirim error 500
		return                                                                                     // Hentikan fungsi
	}

	// Perbarui hanya kolom "password" agar kolom lain (seperti nama, role, created_at) tidak tersentuh
	if err := config.DB.Model(&user).Update("password", string(hashed)).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"pesan": "Gagal menyimpan password baru"}) // Kirim error 500
		return                                                                                  // Hentikan fungsi
	}

	c.JSON(http.StatusOK, gin.H{"pesan": "Password berhasil diubah"}) // Kirim pesan berhasil
}