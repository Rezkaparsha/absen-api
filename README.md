tahapan dalam membuat sebuah project
1. buat dulu folder projectnya di file manager 
2. buka vscode lalu buka terminal dan ketikan go mod init (nama foldernya)
3. bikin file bernama main.go lalu buat test seperti ini:
package main
import "fmt"
func main (){fmt.Println("test atau hello world")}
4. buka terminal lagi lalu install  gin dengan perintah 
go get github.com/gin-gonic/gin nanti saat sudah selesai terinstall nanti bakal otomatis terbuat file go.sum dan beserta isinya
5. nah setelah itu kita buat codingan di main.go
- Di awal (uji coba Gin), isi `main.go` dipakai untuk membuat rute `GET /absen` (lihat data) dan `POST /absen` (kirim data). Data masih disimpan sementara di RAM.
6. Jalankan server di terminal VS Code dengan perintah:
   `go run main.go`
   (Untuk mematikan server, klik terminal lalu tekan `Ctrl + C`)
7. Tes API menggunakan Postman:
   - Lihat data: pilih **GET** -> `http://localhost:8080/absen` -> klik **Send**
   - Tambah data: pilih **POST** -> `http://localhost:8080/absen` -> tab **Body** -> **raw** -> **JSON**, isi misalnya `{"nama": "Budi", "status": "Hadir"}` -> klik **Send**

### Tahap Selanjutnya: Sambungkan ke Database MySQL (Laragon)
8. Nyalakan **Laragon** (`Start All`), buka **phpMyAdmin**, lalu buat database baru (contoh: `db_absen`). Tabelnya tidak perlu dibuat manual.
9. Matikan server dulu (`Ctrl + C`), lalu install GORM & driver MySQL di terminal VS Code:
   - `go get gorm.io/gorm`
   - `go get gorm.io/driver/mysql`
10. Update `main.go` agar terhubung ke MySQL:
    - Buat `struct` (contoh: `Absen`) dengan tag `json:"..."` (untuk Postman) dan `gorm:"..."` (untuk kolom tabel MySQL).
    - Tambahkan `func (Absen) TableName() string { return "absen" }` supaya nama tabel di phpMyAdmin tidak berubah jadi `absens`.
    - Isi `dsn` (alamat MySQL Laragon):
      `root:@tcp(127.0.0.1:3306)/db_absen?charset=utf8mb4&parseTime=True&loc=Local`
    - Sambungkan database dengan `gorm.Open(...)`.
    - Buat tabel otomatis dengan `db.AutoMigrate(&Absen{})`.
    - Di dalam `GET /absen`, ambil semua data dari MySQL dengan `db.Find(&daftarAbsen)`.
    - Di dalam `POST /absen`, simpan data baru ke MySQL dengan `db.Create(&absenBaru)`.
11. Jalankan ulang `go run main.go`, lalu tes lagi di Postman:
    - Kirim data lewat **POST**, lalu cek tabel `absen` di **phpMyAdmin** (data harus masuk).
    - Coba matikan server (`Ctrl + C`), nyalakan lagi, lalu **GET** di Postman (data tidak hilang).

### Contekan Cepat (Jangan Dihafal, Cukup Pahami Tugasnya)
- **Go**: bahasa pemrogramannya
- **Gin (`r`)**: resepsionis yang menerima request dari Postman (`GET`, `POST`)
- **GORM (`db`)**: asisten yang mengobrol dengan MySQL tanpa perlu nulis SQL manual
- **MySQL / phpMyAdmin**: buku absen permanen supaya data tidak hilang
- **Postman**: alat tes pengganti tampilan web/HP
- `if err != nil`: penjaga — artinya "kalau terjadi error, lapor & berhenti"
- `db.Find(...)`: ambil semua data dari tabel (seperti SELECT *)
- `db.Create(...)`: simpan data baru ke tabel (seperti INSERT INTO)
- `200 OK`: berhasil baca data | `201 Created`: berhasil tambah data | `400`: input salah | `500`: database/server error
### Tahap 4: Lengkapi Fitur CRUD (Cari, Ubah, Hapus)
12. Tidak perlu install paket baru — cukup tambahkan rute baru di `main.go`:
    - **Cari berdasarkan nama (`GET /absen?nama=budi`)**
      Ambil kata kunci lewat `c.Query("nama")`, lalu cari dengan `db.Where("nama LIKE ?", "%"+nama+"%").Find(&daftarAbsen)`.
    - **Ubah data (`PUT /absen/:id`)**
      Ambil nomor ID lewat `c.Param("id")`, cari dulu dengan `db.First(&absen, id)`, baca perubahan JSON, lalu simpan dengan `db.Save(&absen)`.
    - **Hapus data (`DELETE /absen/:id`)**
      Cari dulu dengan `db.First(&absen, id)`, lalu hapus dengan `db.Delete(&absen)`.
13. Jalankan ulang `go run main.go`, lalu tes ketiga fitur baru di Postman (dan cek perubahannya di tabel `absen` phpMyAdmin).

### Ringkasan Endpoint `absen-api`
- `GET /absen` -> tampilkan semua data (`200 OK`)
- `GET /absen?nama=kata` -> cari berdasarkan nama (`200 OK`)
- `POST /absen` -> tambah data baru (`201 Created`)
- `PUT /absen/:id` -> ubah nama/status sesuai ID (`200 OK`)
- `DELETE /absen/:id` -> hapus data sesuai ID (`200 OK`)

### Tambahan Contekan Cepat
- `c.Query("nama")`: ambil teks setelah `?nama=` di URL
- `c.Param("id")`: ambil nilai `:id` langsung dari jalur URL (misal `/absen/1`)
- `db.First(...)`: cari satu data berdasarkan ID
- `db.Save(...)`: simpan perubahan data yang sudah ada
- `db.Delete(...)`: hapus data dari tabel MySQL
- `404 Not Found`: data dengan ID tersebut tidak ada di database

### Tahap 5: Tambah Jam Absen Otomatis
14. Tambahkan `"time"` di bagian `import` pada `main.go`.
15. Tambahkan 2 field khusus di dalam `type Absen struct`:
    - `CreatedAt time.Time` (`json:"created_at"`) -> otomatis terisi saat data baru dibuat (`POST`)
    - `UpdatedAt time.Time` (`json:"updated_at"`) -> otomatis diperbarui saat data diubah (`PUT`)
16. Pada rute `PUT /absen/:id`, ubah penyimpanan menjadi `db.Omit("CreatedAt").Save(&absen)` supaya jam absen awal tidak berubah.
17. Jalankan ulang `go run main.go` — `AutoMigrate` otomatis menambahkan kolom `created_at` dan `updated_at` ke tabel `absen` di phpMyAdmin.

### Tahap 6: Rapikan Struktur Folder Proyek
- `models/absen.go` (`package models`): cetakan `struct Absen` dan `TableName()`.
- `config/database.go` (`package config`): variabel `DB` dan fungsi `ConnectDatabase()` untuk konek MySQL Laragon & `AutoMigrate`.
- `handlers/absen_handler.go` (`package handlers`): logika `GetAbsen`, `CreateAbsen`, `UpdateAbsen`, dan `DeleteAbsen` memakai `config.DB` dan `models.Absen`.
- `main.go` (`package main`): hanya memanggil `config.ConnectDatabase()`, mendaftarkan rute Gin ke `handlers.*`, dan menjalankan `r.Run(":8080")`.
- **Aturan penting Go:** Huruf depan besar = boleh dipanggil dari folder/package lain. Nama import mengikuti baris `module` di `go.mod` (`absen-api/...`).

### Tahap 7: Konfigurasi `.env` & `.gitignore`
- Install pembaca `.env`: `go get github.com/joho/godotenv`.
- Simpan konfigurasi sensitif (`DB_USER`, `DB_PASS`, `DB_HOST`, `DB_PORT`, `DB_NAME`, `APP_PORT`, `JWT_SECRET`) di file `.env`.
- Masukkan `.env`, `uploads/`, dan `*.exe` ke `.gitignore` agar tidak pernah ikut ter-push ke GitHub.
- Sediakan `.env.example` sebagai panduan konfigurasi tanpa nilai rahasia.
- Panggil `godotenv.Load()` di awal `main()` sebelum `config.ConnectDatabase()`, lalu baca nilainya dengan `os.Getenv(...)`.

### Tahap 8: Register, Login & Middleware JWT
- Install: `go get github.com/golang-jwt/jwt/v5` dan `go get golang.org/x/crypto`.
- `models/user.go`: tabel `users` dengan `email` unik dan `password` diberi tag `json:"-"`.
- `handlers/auth_handler.go`: `Register` (acak password pakai `bcrypt`) dan `Login` (verifikasi password, kirim token JWT berlaku 24 jam pakai `JWT_SECRET` dari `.env`).
- `middlewares/auth_middleware.go`: memeriksa header `Authorization: Bearer <token>` dan menitipkan `user_id` lewat `c.Set(...)`.
- Di `main.go`, `/register` & `/login` terbuka umum, sedangkan grup `/absen` dilindungi `middlewares.AuthMiddleware()`.

### Tahap 9: Clock-In, Clock-Out, Alasan Terlambat & Hitung Durasi
- Tambah kolom di `models/absen.go`: `UserID`, `Tanggal`, `ClockIn`, `ClockOut`, `DurasiMenit`, `DurasiTeks`, `Terlambat`, `Alasan`.
- Buat `handlers/clock_handler.go` dengan 3 fungsi:
  - `ClockIn` (`POST /absen/clock-in`): cek sudah absen hari ini atau belum, ambil nama langsung dari akun JWT, jika lewat `08:00` status otomatis `Terlambat` dan wajib mengisi `alasan`.
  - `ClockOut` (`POST /absen/clock-out`): catat jam pulang dan hitung selisih menit/jam dari `clock_in` asli.
  - `GetMyAbsen` (`GET /absen/saya`): tampilkan riwayat absen milik user yang sedang login.
- Aturan akhir pekan (Sabtu/Minggu), tanggal merah, dan cek hari bolong akan ditambahkan di tahap berikutnya.

### Tahap 10: Hari Libur & Cek Hari Tanpa Kabar
- `models/holiday.go`: tabel `holidays` dengan `tanggal` (unik, format `YYYY-MM-DD`) dan `keterangan`.
- Daftarkan `&models.Holiday{}` ke `AutoMigrate` di `config/database.go`.
- `handlers/holiday_handler.go`:
  - `GetHolidays` (`GET /holidays`), `CreateHoliday` (`POST /holidays`), `DeleteHoliday` (`DELETE /holidays/:id`).
  - `isHariLibur(t)`: helper untuk mengecek Sabtu, Minggu, dan tanggal merah di tabel `holidays`.
  - `CekStatusHarian` (`GET /absen/status-harian`): mengecek 7 hari kerja terakhir milik user yang login; melewati akhir pekan & tanggal merah, lalu mengembalikan daftar `hari_bolong` serta `perlu_alasan` jika ada hari kerja tanpa kabar.

### Frontend Absen PKL
- Jalankan backend dengan `go run .`, lalu buka `http://localhost:8080`.
- Frontend vanilla berada di `web/` dan disajikan oleh Gin; konfigurasi URL API ada di `web/assets/api.js`.
- Akun baru perlu didaftarkan dari tab **Daftar**, lalu masuk menggunakan email dan password tersebut.
- JWT disimpan di `localStorage` browser dan dikirim pada header Authorization untuk endpoint terlindungi.

  ### Tahap 11: Auto Clock-Out Otomatis Jam 17:00
- Buat `config/scheduler.go` dengan fungsi `StartAutoClockOut()` yang berjalan di latar belakang (*goroutine*) menggunakan `time.NewTicker(1 * time.Minute)`.
- Jika waktu sudah `>= 17:00`, cari semua absen hari ini yang `clock_in` terisi tapi `clock_out` masih `NULL`, lalu isi otomatis `clock_out = 17:00:00` beserta `durasi_menit` dan `durasi_teks`.
- Panggil `config.StartAutoClockOut()` di `main.go` tepat setelah `config.ConnectDatabase()`.

### Tahap 13: Izin/Sakit (Tutup Hari Bolong) & Rekap Bulanan
- Buat `handlers/izin_rekap_handler.go`:
  - `CreateIzin` (`POST /absen/izin`): mencatat status `Izin` atau `Sakit` beserta `alasan` untuk tanggal tertentu (format `YYYY-MM-DD`) guna menutup daftar `hari_bolong` pada `GET /absen/status-harian`.
  - `GetRekapBulanan` (`GET /absen/rekap?bulan=YYYY-MM`): menghitung ringkasan kehadiran bulanan milik user yang login (`total_hadir`, `total_terlambat`, `total_izin`, `total_sakit`, `total_menit`, `total_jam_kerja`).
- Daftarkan kedua rute tersebut di grup `/absen` pada `main.go`.


### Tambahan (Melengkapi Tahap 12 yang Belum Tercatat): Upload Foto Bukti & Kolom Absen
- Menambahkan rute `POST /absen/:id/foto` (`handlers.UploadFotoSelfie`) untuk mengunggah foto bukti absen yang disimpan di folder `uploads/` dan disajikan statis lewat `/uploads/*filepath`.
- Menambahkan kolom `lokasi_kerja`, `catatan`, dan `foto_bukti` pada data absensi (saat export Excel, `foto_bukti` menyimpan path file di server agar ukuran `.xlsx` tetap ringan).

### Tahap 14: Profil Akun, Role Admin, & Manajemen User
- Menambahkan middleware `middlewares.AdminOnly()` untuk membatasi endpoint khusus admin.
- Endpoint profil akun (semua user login):
  - `GET /me` (`handlers.GetMe`)
  - `PUT /me/password` (`handlers.ChangePassword`)
- Pendaftaran akun terbuka (`/register`) diganti menjadi pengelolaan akun oleh admin:
  - `GET /admin/users` (`handlers.GetAdminUsers`)
  - `GET /admin/users/:id` (`handlers.GetAdminUserByID`)
  - `POST /admin/users` (`handlers.CreateAdminUser`)
  - `PUT /admin/users/:id` (`handlers.UpdateAdminUser`)
  - `DELETE /admin/users/:id` (`handlers.DeleteAdminUser`)
- Penambahan, penghapusan, dan sinkronisasi hari libur kini dibatasi khusus admin: `POST /holidays`, `DELETE /holidays/:id`, dan `POST /holidays/sync` (`handlers.SyncHolidays`).

### Tahap 15: Filter Absensi Admin, Export Excel, & Proteksi `GET /absen`
- `GET /absen` kini dilindungi `middlewares.AdminOnly()` agar user biasa tidak dapat melihat data absen user lain (user biasa memakai `GET /absen/saya`).
- `GET /admin/absen` (`handlers.GetAdminAbsen`): menampilkan data absensi seluruh user dengan filter query (`periode`, `tanggal`, `status`), objek `ringkasan` (`total_data`, `total_hadir`, `total_terlambat`, `total_izin`, `total_sakit`, `total_tidak_masuk`, `total_durasi_menit`, `total_durasi_teks`), serta daftar `tidak_masuk`.
- `GET /admin/absen/export` (`handlers.ExportAdminAbsenExcel`): mengunduh laporan Excel (`.xlsx`) menggunakan pustaka `excelize` berisi 2 sheet (`Data Absensi` dan `Ringkasan`). Di Postman, klik tanda panah di kanan tombol **Send** lalu pilih **Download response**.

### Catatan PR Sesi Berikutnya
- Rapikan formatting export Excel di kode Go: aktifkan `WrapText` pada kolom `Alasan`, `Catatan`, dan `Foto Bukti` agar teks tidak terpotong, perlebar ukuran kolom, seragamkan separator path `\` menjadi `/`, dan pertimbangkan mengubah path foto menjadi tautan (*hyperlink*).
- Cek tampilan sheet `Ringkasan` serta uji variasi filter `?periode=harian` dan `?status=terlambat`.

### Tambahan (Melengkapi Tahap 12): Upload Foto Bukti & Kolom Absen
- Menambahkan rute `POST /absen/:id/foto` (`handlers.UploadFotoSelfie`) untuk mengunggah foto bukti absen ke folder `uploads/` (disajikan statis lewat `/uploads/*filepath`).
- Menambahkan kolom `lokasi_kerja`, `catatan`, dan `foto_bukti` pada data absensi (saat export Excel, `foto_bukti` disimpan sebagai tautan path ke server agar ukuran `.xlsx` tetap ringan).

### Tahap 14: Profil Akun, Role Admin, & Manajemen User
- Menambahkan middleware `middlewares.AdminOnly()` untuk membatasi endpoint khusus admin.
- Endpoint profil akun (semua user login):
  - `GET /me` (`handlers.GetMe`)
  - `PUT /me/password` (`handlers.ChangePassword`)
- Pendaftaran akun terbuka (`/register`) diganti menjadi pengelolaan akun oleh admin:
  - `GET /admin/users` (`handlers.GetAdminUsers`)
  - `GET /admin/users/:id` (`handlers.GetAdminUserByID`)
  - `POST /admin/users` (`handlers.CreateAdminUser`)
  - `PUT /admin/users/:id` (`handlers.UpdateAdminUser`)
  - `DELETE /admin/users/:id` (`handlers.DeleteAdminUser`)
- Penambahan, penghapusan, dan sinkronisasi hari libur dibatasi khusus admin: `POST /holidays`, `DELETE /holidays/:id`, dan `POST /holidays/sync` (`handlers.SyncHolidays`).

### Tahap 15: Filter Absensi Admin, Export Excel, & Proteksi `GET /absen`
- `GET /absen` kini dilindungi `middlewares.AdminOnly()` agar user biasa tidak dapat melihat data absen user lain (user biasa memakai `GET /absen/saya`).
- `GET /admin/absen` (`handlers.GetAdminAbsen`): menampilkan data absensi seluruh user dengan filter query (`periode`, `tanggal`, `dari`, `sampai`, `status`, `q`, `user_id`), objek `ringkasan`, serta daftar `tidak_masuk`.
- `GET /admin/absen/export` (`handlers.ExportAdminAbsenExcel`): mengunduh laporan Excel (`.xlsx`) menggunakan `excelize/v2` berisi 2 sheet (`Data Absensi` dan `Ringkasan`), lengkap dengan border tabel, `WrapText`, tinggi baris otomatis, normalisasi path `/`, dan *hyperlink* pada kolom `Foto Bukti`.

### Catatan Lanjutan
- Merombak tampilan frontend di folder `web/` (Langkah 7): pisahkan tampilan User/Admin, kamera langsung (`getUserMedia`), serta integrasi monitoring & export Excel admin.