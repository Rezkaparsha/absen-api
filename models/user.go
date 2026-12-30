package models // Menandakan file ini berada di folder/package "models" (cetakan tabel database)

import (
	"time" // Paket bawaan Go untuk tipe data waktu/tanggal (time.Time)

	"gorm.io/gorm" // Paket GORM; dipakai di sini untuk tipe data gorm.DeletedAt (soft delete)
)

// Struct User mewakili 1 baris data di tabel "users" pada MySQL
// (Catatan: GORM otomatis mengubah nama struct "User" menjadi tabel "users" di phpMyAdmin)
type User struct {
	ID        uint           `json:"id" gorm:"primaryKey"`                        // ID unik angka positif, otomatis terisi & naik (Auto Increment)
	Nama      string         `json:"nama" gorm:"size:100;not null"`               // Nama lengkap, maksimal 100 karakter, wajib diisi (tidak boleh NULL)
	Email     string         `json:"email" gorm:"size:100;uniqueIndex;not null"`  // Email untuk login, wajib diisi & tidak boleh kembar antar akun
	Password  string         `json:"-" gorm:"size:255;not null"`                  // Password hasil acak bcrypt; tag json:"-" artinya TIDAK PERNAH dikirim ke JSON/Postman
	Role      string         `json:"role" gorm:"size:20;not null;default:'user'"` // Hak akses: "admin" atau "user"; kalau kosong otomatis diisi 'user'
	IsActive  bool           `json:"is_active" gorm:"default:true"`               // Status akun: true = boleh login, false = akun dibekukan sementara
	CreatedAt time.Time      `json:"created_at"`                                  // Jam/tanggal akun dibuat (diisi otomatis oleh GORM)
	UpdatedAt time.Time      `json:"updated_at"`                                  // Jam/tanggal data akun terakhir diubah (diperbarui otomatis oleh GORM)
	DeletedAt gorm.DeletedAt `json:"-" gorm:"index"`                              // Soft delete: saat dihapus, baris tidak lenyap dari MySQL melainkan hanya diberi cap tanggal hapus
}

func (User) TableName() string {
	return "users"
}