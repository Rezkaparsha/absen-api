# Absen PKL (`absen-api`)

Aplikasi absensi PKL berbasis **Go (Gin + GORM + MySQL)** dengan frontend vanilla di folder `web/` (tema **Obsidian Glass / Warm Stone**), dilengkapi autentikasi JWT, pemisahan role **User** dan **Admin**, kamera selfie langsung, penutupan hari bolong (Izin/Sakit), auto clock-out jam 17:00, sinkronisasi hari libur nasional, dan export laporan Excel (`.xlsx`).

---

## Struktur Proyek

```text
absen-api/
├── config/
│   ├── database.go            # Koneksi MySQL & AutoMigrate
│   ├── scheduler.go           # Auto clock-out otomatis jam 17:00
│   └── seed.go                # Seeding akun admin awal dari .env
├── handlers/
│   ├── absen_handler.go       # CRUD dasar absensi
│   ├── admin_absen_handler.go # Filter monitoring admin & export Excel
│   ├── admin_user_handler.go  # Manajemen akun user oleh admin
│   ├── auth_handler.go        # Login, profil (/me), & ganti password
│   ├── clock_handler.go       # Clock-in, clock-out, & riwayat pribadi
│   ├── holiday_handler.go     # Kelola hari libur & cek status harian
│   ├── holiday_sync_handler.go# Sinkronisasi libur nasional (.ics)
│   ├── izin_rekap_handler.go  # Pengajuan izin/sakit & rekap bulanan
│   └── upload_handler.go      # Upload foto bukti absen
├── middlewares/
│   └── auth_middleware.go     # Validasi JWT & pembatasan role AdminOnly
├── models/
│   ├── absen.go               # Struct & tabel absen
│   ├── holiday.go             # Struct & tabel holidays
│   └── user.go                # Struct & tabel users
├── web/
│   ├── index.html             # Halaman utama aplikasi
│   └── assets/
│       ├── api.js             # Helper request API & header Authorization
│       ├── app.js             # Logika UI, kamera, validasi, & navigasi
│       └── styles.css         # Desain Bento, tema gelap/terang, responsif
├── uploads/                   # Penyimpanan foto bukti (di-ignore Git)
├── .env                       # Konfigurasi rahasia lokal (di-ignore Git)
├── .gitignore
├── go.mod
├── go.sum
├── main.go                    # Entry point & pendaftaran rute Gin
└── README.md
```

---

## Cara Menjalankan Proyek

1. Nyalakan **Laragon** (`Start All`), buka **phpMyAdmin**, dan buat database (contoh: `db_absen`). Tabel akan dibuat otomatis oleh `AutoMigrate`.
2. Buat file `.env` di root proyek dengan konfigurasi berikut (sesuaikan nilainya):
   ```env
   DB_USER=root
   DB_PASS=
   DB_HOST=127.0.0.1
   DB_PORT=3306
   DB_NAME=db_absen
   APP_PORT=8080
   JWT_SECRET=ganti-dengan-rahasia-panjang
   ADMIN_NAME=Admin PKL
   ADMIN_EMAIL=admin@absen.local
   ADMIN_PASSWORD=ganti-dengan-password-aman
   REQUIRE_SELFIE=true
   HOLIDAY_FEED_URL=
   ```
3. Jalankan server dari root proyek:
   ```bash
   go run .
   ```
4. Buka browser di `http://localhost:8080`. Untuk menghentikan server, tekan `Ctrl + C` di terminal.

> **Catatan file lokal:** Pastikan `.env`, `uploads/`, `*.exe`, `*.log`, serta folder lokal Postman (`.postman/` dan `postman/`) tercantum di `.gitignore` agar token, password, dan file sementara tidak ikut ter-push ke GitHub.

---

## Ringkasan Endpoint Utama

### Auth & Profil
| Method | Endpoint | Akses | Fungsi |
| :--- | :--- | :--- | :--- |
| `POST` | `/login` | Publik | Masuk dengan email & password, mengembalikan token JWT |
| `GET` | `/me` | User Login | Melihat profil akun yang sedang login |
| `PUT` | `/me/password` | User Login | Mengganti password akun sendiri |

### Absensi User & Hari Libur
| Method | Endpoint | Akses | Fungsi |
| :--- | :--- | :--- | :--- |
| `GET` | `/absen/status-harian` | User Login | Cek status hari libur & daftar `hari_bolong` (7 hari kerja terakhir) |
| `POST` | `/absen/clock-in` | User Login | Absen masuk (otomatis `Terlambat` jika lewat `08:00`) |
| `POST` | `/absen/clock-out` | User Login | Absen pulang & hitung durasi kerja |
| `POST` | `/absen/:id/foto` | User Login | Upload foto bukti absen ke `uploads/` |
| `POST` | `/absen/izin` | User Login | Catat `Izin` / `Sakit` (untuk menutup hari bolong) |
| `GET` | `/absen/saya` | User Login | Riwayat absensi milik user yang sedang login |
| `GET` | `/absen/rekap?bulan=YYYY-MM` | User Login | Ringkasan kehadiran bulanan pribadi |
| `GET` | `/holidays` | Login / Umum | Lihat daftar hari libur |
| `GET` | `/uploads/*filepath` | Statis | Akses file foto bukti absen |

### Khusus Admin (`AdminOnly`)
| Method | Endpoint | Fungsi |
| :--- | :--- | :--- |
| `GET` | `/absen` | Lihat seluruh data absen (mendukung query `?nama=kata`) |
| `GET` | `/admin/absen` | Monitoring absen dengan filter `periode`, `tanggal`, `dari`, `sampai`, `status`, `q`, `user_id` |
| `GET` | `/admin/absen/export` | Unduh laporan Excel (`.xlsx`) 2 sheet (`Data Absensi` & `Ringkasan`) |
| `GET` | `/admin/users` | Lihat daftar seluruh akun user |
| `GET` | `/admin/users/:id` | Lihat detail satu akun user |
| `POST` | `/admin/users` | Tambah akun user baru |
| `PUT` | `/admin/users/:id` | Ubah data, role, status aktif, atau password user |
| `DELETE` | `/admin/users/:id` | Hapus akun user |
| `POST` | `/holidays` | Tambah hari libur manual |
| `DELETE` | `/holidays/:id` | Hapus hari libur |
| `POST` | `/holidays/sync` | Sinkronisasi hari libur nasional dari feed `.ics` |

---

## Contekan Cepat (Konsep Dasar)

| Istilah / Fungsi | Tugasnya |
| :--- | :--- |
| **Go** | Bahasa pemrograman backend |
| **Gin (`r`)** | Resepsionis yang menerima request HTTP (`GET`, `POST`, `PUT`, `DELETE`) |
| **GORM (`db`)** | Asisten ORM yang berkomunikasi dengan MySQL tanpa menulis SQL manual |
| **MySQL / phpMyAdmin** | Penyimpanan data permanen agar tidak hilang saat server dimatikan |
| **Postman** | Alat uji API pengganti frontend |
| `if err != nil` | Penjaga: jika terjadi error, laporkan dan hentikan proses |
| `c.Query("nama")` | Ambil teks query setelah `?nama=` di URL |
| `c.Param("id")` | Ambil parameter `:id` langsung dari jalur URL (misal `/absen/1`) |
| `db.Find(...)` | Ambil semua data dari tabel (`SELECT *`) |
| `db.First(...)` | Cari satu data berdasarkan ID |
| `db.Create(...)` | Simpan data baru (`INSERT INTO`) |
| `db.Save(...)` | Simpan perubahan data yang sudah ada |
| `db.Delete(...)` | Hapus data dari tabel MySQL |
| `200 OK` / `201 Created` | Berhasil baca/ubah data / berhasil tambah data baru |
| `400` / `404` / `500` | Input salah / data tidak ditemukan / error server atau database |

---

## Catatan Tahapan Pembuatan Proyek

### Tahap 1–3: Inisialisasi Go, Gin, & Koneksi MySQL (Laragon)
1. Buat folder proyek (`absen-api`), buka di VS Code, lalu jalankan `go mod init absen-api`.
2. Buat `main.go` awal untuk uji coba (`fmt.Println("test atau hello world")`).
3. Install Gin: `go get github.com/gin-gonic/gin` (`go.sum` otomatis terbentuk).
4. Uji coba rute awal `GET /absen` dan `POST /absen` dengan penyimpanan sementara di RAM, lalu tes lewat Postman (`go run main.go`).
5. Buat database `db_absen` di phpMyAdmin (Laragon), lalu install GORM dan driver MySQL:
   ```bash
   go get gorm.io/gorm
   go get gorm.io/driver/mysql
   ```
6. Buat `struct Absen` dengan tag `json:"..."` dan `gorm:"..."`, serta `func (Absen) TableName() string { return "absen" }` agar nama tabel tetap `absen`.
7. Hubungkan ke MySQL memakai DSN:
   `root:@tcp(127.0.0.1:3306)/db_absen?charset=utf8mb4&parseTime=True&loc=Local`
   lalu jalankan `db.AutoMigrate(&Absen{})`, ganti `GET` ke `db.Find(...)`, dan `POST` ke `db.Create(...)`.

### Tahap 4: Lengkapi CRUD Dasar (Cari, Ubah, Hapus)
- **Cari (`GET /absen?nama=kata`):** gunakan `c.Query("nama")` dan `db.Where("nama LIKE ?", "%"+nama+"%").Find(&daftarAbsen)`.
- **Ubah (`PUT /absen/:id`):** ambil `c.Param("id")`, cari dengan `db.First(&absen, id)`, bind JSON, lalu simpan dengan `db.Save(&absen)`.
- **Hapus (`DELETE /absen/:id`):** cari dengan `db.First(&absen, id)`, lalu hapus dengan `db.Delete(&absen)`.

### Tahap 5: Jam Absen Otomatis
- Import `"time"` dan tambahkan `CreatedAt time.Time` (`json:"created_at"`) serta `UpdatedAt time.Time` (`json:"updated_at"`) pada `struct Absen`.
- Pada `PUT /absen/:id`, gunakan `db.Omit("CreatedAt").Save(&absen)` agar waktu buat awal tidak berubah.

### Tahap 6: Rapikan Struktur Folder
- Pisahkan kode ke `models/absen.go`, `config/database.go`, `handlers/absen_handler.go`, dan sisakan pendaftaran rute serta `r.Run(...)` di `main.go`.
- **Aturan Go:** Nama fungsi/struct berhuruf depan besar agar bisa dipanggil dari package lain, dengan path import mengikuti nama module di `go.mod` (`absen-api/...`).

### Tahap 7: Konfigurasi `.env` & `.gitignore`
- Install `go get github.com/joho/godotenv`.
- Pindahkan nilai sensitif (`DB_*`, `APP_PORT`, `JWT_SECRET`, dll.) ke `.env`, panggil `godotenv.Load()` di awal `main()`, dan baca dengan `os.Getenv(...)`.
- Masukkan `.env`, `uploads/`, `*.exe`, `*.log`, `.postman/`, dan `postman/` ke `.gitignore`.

### Tahap 8: Autentikasi JWT & Hash Password
- Install `go get github.com/golang-jwt/jwt/v5` dan `go get golang.org/x/crypto`.
- `models/user.go`: tabel `users` dengan `email` unik dan `password` bertag `json:"-"`.
- `handlers/auth_handler.go`: hash password memakai `bcrypt` dan verifikasi login untuk menerbitkan token JWT 24 jam. *(Catatan: endpoint `/register` publik dari tahap awal kemudian diganti dengan pengelolaan akun oleh admin pada Tahap 14.)*
- `middlewares/auth_middleware.go`: cek header `Authorization: Bearer <token>` dan titipkan `user_id` lewat `c.Set(...)`.

### Tahap 9: Clock-In, Clock-Out, Terlambat, & Durasi
- Tambah kolom di `models/absen.go`: `UserID`, `Tanggal`, `ClockIn`, `ClockOut`, `DurasiMenit`, `DurasiTeks`, `Terlambat`, `Alasan`.
- `handlers/clock_handler.go`:
  - `ClockIn` (`POST /absen/clock-in`): cek absensi hari ini, ambil identitas dari JWT, otomatis set `Terlambat` dan wajib `alasan` jika lewat `08:00`.
  - `ClockOut` (`POST /absen/clock-out`): simpan jam pulang dan hitung selisih durasi dari `clock_in`.
  - `GetMyAbsen` (`GET /absen/saya`): tampilkan riwayat absensi pribadi user login.

### Tahap 10: Hari Libur & Cek Hari Bolong
- `models/holiday.go`: tabel `holidays` (`tanggal` unik format `YYYY-MM-DD`, `keterangan`), didaftarkan ke `AutoMigrate`.
- `handlers/holiday_handler.go`: kelola hari libur, helper `isHariLibur(t)` (Sabtu, Minggu, dan tanggal merah), serta `CekStatusHarian` (`GET /absen/status-harian`) untuk mendeteksi `hari_bolong` selama 7 hari kerja terakhir.

### Tahap 11: Auto Clock-Out Jam 17:00
- `config/scheduler.go`: fungsi `StartAutoClockOut()` berjalan di *goroutine* dengan `time.NewTicker(1 * time.Minute)`.
- Saat waktu `>= 17:00`, otomatis mengisi `clock_out = 17:00:00` beserta `durasi_menit` dan `durasi_teks` bagi absensi hari ini yang belum clock-out. Dipanggil di `main.go` setelah `config.ConnectDatabase()`.

### Tahap 12: Upload Foto Bukti & Kolom Tambahan Absen
- Tambah kolom `lokasi_kerja`, `catatan`, dan `foto_bukti` pada model absen.
- `handlers/upload_handler.go`: rute `POST /absen/:id/foto` (`handlers.UploadFotoSelfie`) menyimpan file ke `uploads/` dan disajikan statis lewat `/uploads/*filepath`.

### Tahap 13: Izin/Sakit & Rekap Bulanan
- `handlers/izin_rekap_handler.go`:
  - `CreateIzin` (`POST /absen/izin`): mencatat `Izin` atau `Sakit` + `alasan` untuk menutup `hari_bolong`.
  - `GetRekapBulanan` (`GET /absen/rekap?bulan=YYYY-MM`): menghitung `total_hadir`, `total_terlambat`, `total_izin`, `total_sakit`, `total_menit`, dan `total_jam_kerja`.

### Tahap 14: Profil Akun, Role Admin, & Manajemen User
- `config/seed.go`: seeding akun admin awal dari `.env`.
- `middlewares.AdminOnly()`: membatasi endpoint khusus admin.
- Tambah endpoint profil (`GET /me`, `PUT /me/password`) dan ganti `/register` publik menjadi CRUD user khusus admin (`GET/POST/PUT/DELETE /admin/users`).
- Batasi `POST /holidays`, `DELETE /holidays/:id`, dan `POST /holidays/sync` (`handlers.SyncHolidays`) hanya untuk admin.

### Tahap 15: Monitoring Admin & Export Excel
- Lindungi `GET /absen` dengan `middlewares.AdminOnly()`.
- `GET /admin/absen` (`handlers.GetAdminAbsen`): filter query `periode`, `tanggal`, `dari`, `sampai`, `status`, `q`, `user_id`, lengkap dengan objek `ringkasan` dan daftar `tidak_masuk`.
- `GET /admin/absen/export` (`handlers.ExportAdminAbsenExcel`): unduh laporan `.xlsx` memakai `excelize/v2` berisi 2 sheet (`Data Absensi` dan `Ringkasan`), border tabel, `WrapText`, tinggi baris otomatis, normalisasi path `/`, dan hyperlink pada kolom `Foto Bukti`. (Di Postman, klik panah di kanan tombol **Send** → **Download response**.)

### Tahap 16: Frontend Web (`web/`)
- Frontend vanilla disajikan langsung oleh Gin melalui `http://localhost:8080`, dengan JWT disimpan di `localStorage` (`web/assets/api.js`).
- **Tampilan & UX:** tema ganda **Obsidian Glass** (gelap) dan **Warm Stone** (terang), layout Bento responsif desktop/mobile, serta pemisahan menu **User** dan **Admin**.
- **Fitur User:** Clock-In dengan validasi form (`lokasi_kerja`, `catatan`, serta `alasan` jika terlambat), kamera selfie langsung (`getUserMedia`), Clock-Out, pengajuan Izin/Sakit, Riwayat + *lightbox* foto bukti, Rekap bulanan, dan Ganti Password.
- **Fitur Admin:** Monitoring & filter absensi, Export Excel `.xlsx`, Kelola User (tambah, edit tanpa wajib ubah password, aktif/nonaktif, hapus), dan Kelola/Sinkron Hari Libur.
- *Catatan akses kamera di HP:* `getUserMedia` hanya diizinkan browser pada `localhost` atau `https://` (jika diakses lewat IP HTTP lokal, gunakan HTTPS atau tunneling)..