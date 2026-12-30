package config // Satu package dengan database.go dan scheduler.go (bisa memakai variabel DB langsung)

import (
	"errors"  // Dipakai untuk mengecek jenis error secara aman lewat errors.Is(...)
	"log"     // Dipakai untuk mencetak pesan info/peringatan/error ke terminal
	"os"      // Dipakai untuk membaca isi file .env lewat os.Getenv(...)
	"strings" // Dipakai untuk merapikan teks (buang spasi / ubah ke huruf kecil)

	"absen-api/models" // Mengambil cetakan struct User dari folder models

	"golang.org/x/crypto/bcrypt" // Dipakai untuk mengacak (hash) password admin sebelum masuk database
	"gorm.io/gorm"               // Dipakai untuk konstanta gorm.ErrRecordNotFound dan struct gorm.DeletedAt
)

// SeedAdmin mengecek apakah sudah ada admin di database; kalau belum ada, buat otomatis dari .env
func SeedAdmin() {
	var count int64 // Menyiapkan variabel angka untuk menampung jumlah admin
	// Menghitung jumlah baris di tabel users yang kolom role-nya = 'admin' (baris yang ter-soft-delete otomatis dilewati GORM)
	if err := DB.Model(&models.User{}).Where("role = ?", "admin").Count(&count).Error; err != nil {
		log.Println("Gagal mengecek akun admin:", err) // Cetak error jika query gagal
		return                                         // Hentikan fungsi supaya tidak melanjutkan proses yang error
	}
	if count > 0 { // Jika sudah ada minimal 1 admin di database
		return // Langsung keluar, tidak perlu membuat admin lagi
	}

	// Membaca data admin awal dari file .env
	nama := strings.TrimSpace(os.Getenv("ADMIN_NAME"))                    // Ambil ADMIN_NAME dan buang spasi di awal/akhir
	email := strings.ToLower(strings.TrimSpace(os.Getenv("ADMIN_EMAIL"))) // Ambil ADMIN_EMAIL, buang spasi, ubah jadi huruf kecil semua
	password := os.Getenv("ADMIN_PASSWORD")                               // Ambil ADMIN_PASSWORD apa adanya (jangan di-trim karena spasi bisa saja bagian password)

	// Jika email atau password di .env masih kosong, batalkan proses seed agar tidak bikin akun rusak
	if email == "" || password == "" {
		log.Println("Info: ADMIN_EMAIL / ADMIN_PASSWORD belum diisi di .env, seed admin dilewati")
		return
	}
	// Jika nama di .env kosong, beri nama bawaan "Admin PKL"
	if nama == "" {
		nama = "Admin PKL"
	}

	// Cek apakah email tersebut sebenarnya sudah pernah ada (termasuk yang pernah ter-soft-delete)
	var existing models.User
	// Unscoped() memaksa GORM mencari juga baris yang kolom deleted_at-nya sudah terisi (supaya tidak bentrok uniqueIndex email)
	err := DB.Unscoped().Where("email = ?", email).First(&existing).Error
	if err == nil { // err == nil artinya akun dengan email itu DITEMUKAN
		existing.Role = "admin"               // Naikkan perannya menjadi "admin"
		existing.IsActive = true              // Pastikan statusnya aktif (boleh login)
		existing.DeletedAt = gorm.DeletedAt{} // Kosongkan deleted_at (menghidupkan kembali akun yang sempat terhapus)
		// Simpan perubahan dengan Unscoped() agar baris soft-deleted tetap bisa diperbarui
		if err := DB.Unscoped().Save(&existing).Error; err != nil {
			log.Println("Gagal menaikkan role admin:", err)
			return
		}
		log.Printf("Seed admin: akun '%s' dijadikan admin\n", email)
		return // Selesai, tidak perlu bikin baris baru lagi
	}
	// Jika error yang terjadi BUKAN karena "data tidak ketemu" (misalnya MySQL tiba-tiba mati), berhenti & laporkan
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		log.Println("Gagal mengecek email admin:", err)
		return
	}

	// Jika email memang belum pernah ada sama sekali: acak password memakai algoritma bcrypt
	hashed, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		log.Println("Gagal hash password admin:", err)
		return
	}

	// Merangkai data akun admin baru ke dalam struct models.User
	admin := models.User{
		Nama:     nama,           // Nama dari .env (atau default "Admin PKL")
		Email:    email,          // Email huruf kecil dari .env
		Password: string(hashed), // Ubah hasil hash dari []byte menjadi teks string untuk disimpan ke MySQL
		Role:     "admin",        // Beri peran admin
		IsActive: true,           // Langsung aktif
	}
	// Memasukkan data admin baru ke tabel users di MySQL
	if err := DB.Create(&admin).Error; err != nil {
		log.Println("Gagal membuat akun admin:", err)
		return
	}
	// Cetak info berhasil di terminal saat server menyala
	log.Printf("Seed admin berhasil: %s (%s)\n", admin.Nama, admin.Email)
}