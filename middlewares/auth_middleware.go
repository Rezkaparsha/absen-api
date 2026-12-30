package middlewares // Menandakan file ini berada di folder/package "middlewares" (satpam/penjaga rute)

import (
	"errors"   // Dipakai untuk membuat pesan error sederhana dengan errors.New(...)
	"net/http" // Dipakai untuk konstanta kode status HTTP (401, 403, 500)
	"os"       // Dipakai untuk membaca nilai JWT_SECRET dari file .env
	"strings"  // Dipakai untuk merapikan dan memotong teks header Authorization

	"absen-api/config" // Mengakses koneksi database config.DB
	"absen-api/models" // Mengakses cetakan struct User

	"github.com/gin-gonic/gin"     // Framework Gin (gin.Context, gin.HandlerFunc, gin.H)
	"github.com/golang-jwt/jwt/v5" // Library pembuat dan pemeriksa token JWT
)

// AuthMiddleware mengecek apakah request membawa token JWT yang valid dan akunnya masih aktif
func AuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) { // Fungsi yang dijalankan sebelum masuk ke handler utama
		authHeader := strings.TrimSpace(c.GetHeader("Authorization")) // Ambil header Authorization lalu buang spasi berlebih
		if authHeader == "" {                                         // Jika header Authorization kosong
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"pesan": "Silakan login terlebih dahulu (token tidak ditemukan)"}) // Hentikan request dengan status 401
			return                                                                                                                 // Keluar dari middleware
		}

		// Pisahkan header menjadi 2 bagian: kata "Bearer" dan isi tokennya
		parts := strings.SplitN(authHeader, " ", 2) // Potong berdasarkan spasi pertama saja (maks 2 potongan)
		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") || strings.TrimSpace(parts[1]) == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"pesan": "Format token tidak valid (gunakan: Bearer <token>)"}) // Tolak jika format bukan "Bearer <token>"
			return                                                                                                                // Keluar dari middleware
		}
		tokenString := strings.TrimSpace(parts[1]) // Ambil teks token JWT-nya saja

		secret := os.Getenv("JWT_SECRET") // Ambil kunci rahasia JWT dari file .env
		if secret == "" {                 // Cegah verifikasi menggunakan kunci kosong (berbahaya)
			c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"pesan": "Konfigurasi JWT_SECRET belum diisi di server"}) // Kirim error 500
			return                                                                                                                // Keluar dari middleware
		}

		// Periksa keaslian tanda tangan JWT dan masa kedaluwarsanya
		token, err := jwt.Parse(tokenString, func(t *jwt.Token) (interface{}, error) {
			if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok { // Pastikan algoritma token adalah HMAC (HS256), bukan algoritma palsu
				return nil, errors.New("metode tanda tangan token tidak valid") // Tolak jika algoritma berbeda
			}
			return []byte(secret), nil // Kembalikan kunci rahasia dalam bentuk []byte untuk mencocokkan tanda tangan
		})
		if err != nil || !token.Valid { // Jika gagal di-parse, tanda tangan palsu, atau token sudah kedaluwarsa
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"pesan": "Token tidak valid atau sudah kedaluwarsa"}) // Kirim error 401
			return                                                                                                      // Keluar dari middleware
		}

		claims, ok := token.Claims.(jwt.MapClaims) // Ubah isi data token (payload) menjadi map agar mudah dibaca
		if !ok {                                   // Jika format claims tidak sesuai
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"pesan": "Isi token tidak dapat dibaca"}) // Kirim error 401
			return                                                                                         // Keluar dari middleware
		}

		if _, hasExp := claims["exp"]; !hasExp { // Wajibkan token memiliki waktu kedaluwarsa (exp)
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"pesan": "Token tidak memiliki masa berlaku"}) // Kirim error 401
			return                                                                                              // Keluar dari middleware
		}

		userIDFloat, ok := claims["user_id"].(float64) // Di JSON, angka selalu terbaca sebagai float64
		if !ok || userIDFloat <= 0 {                   // Pastikan user_id benar-benar angka positif
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"pesan": "ID pengguna di dalam token tidak valid"}) // Kirim error 401
			return                                                                                                   // Keluar dari middleware
		}
		userID := uint(userIDFloat) // Ubah tipe angka dari float64 menjadi uint sesuai tipe User.ID

		// Cek ulang kondisi akun langsung ke database (supaya akun yang dihapus/dinonaktifkan langsung tertolak)
		var user models.User                                         // Menyiapkan wadah data user
		if err := config.DB.First(&user, userID).Error; err != nil { // Cari user aktif berdasarkan ID (soft-delete otomatis dilewati GORM)
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"pesan": "Akun sudah tidak tersedia atau telah dihapus"}) // Kirim error 401
			return                                                                                                         // Keluar dari middleware
		}
		if !user.IsActive { // Jika akun dibekukan oleh admin (is_active = false)
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"pesan": "Akun Anda sedang dinonaktifkan oleh admin"}) // Kirim error 403
			return                                                                                                   // Keluar dari middleware
		}

		// Simpan data user terbaru ke context Gin agar bisa dipakai oleh semua handler di bawahnya
		c.Set("user_id", user.ID)     // Simpan ID user (uint) — cocok dengan seluruh handler lama
		c.Set("user_role", user.Role) // Simpan role terbaru dari DB ("admin" atau "user")
		c.Set("user_nama", user.Nama) // Simpan nama user agar mudah diakses jika dibutuhkan

		c.Next() // Lanjutkan request ke middleware berikutnya atau ke handler tujuan
	}
}

// AdminOnly membatasi rute tertentu agar hanya bisa diakses oleh user dengan role "admin"
func AdminOnly() gin.HandlerFunc {
	return func(c *gin.Context) { // Dijalankan SETELAH AuthMiddleware()
		roleVal, exists := c.Get("user_role") // Ambil role yang sebelumnya dititipkan oleh AuthMiddleware
		if !exists {                          // Jika user_role belum ada (misal lupa pasang AuthMiddleware duluan)
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"pesan": "Sesi login tidak ditemukan"}) // Kirim error 401
			return                                                                                       // Keluar dari middleware
		}

		role, ok := roleVal.(string) // Pastikan tipe data user_role adalah string
		if !ok || role != "admin" {  // Jika bukan admin
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"pesan": "Akses ditolak: fitur ini khusus admin"}) // Kirim error 403 (Forbidden)
			return                                                                                               // Keluar dari middleware
		}

		c.Next() // Izinkan admin melanjutkan request ke handler tujuan
	}
}