package handlers // Menandakan file ini berada di folder/package "handlers"

import (
	"errors"   // Dipakai untuk mengecek jenis error database lewat errors.Is(...)
	"net/http" // Dipakai untuk konstanta status HTTP (200, 201, 400, 401, 404, 409, 500)
	"net/mail" // Paket bawaan Go untuk memvalidasi format penulisan email
	"strconv"  // Dipakai untuk mengubah parameter URL ":id" dari string menjadi angka uint
	"strings"  // Dipakai untuk merapikan teks (buang spasi, ubah ke huruf kecil, pecah string)

	"absen-api/config" // Mengakses koneksi database config.DB
	"absen-api/models" // Mengakses cetakan struct User

	"github.com/gin-gonic/gin"   // Framework Gin untuk membaca request & mengirim response JSON
	"golang.org/x/crypto/bcrypt" // Library untuk mengacak (hash) password user baru / reset password
	"gorm.io/gorm"               // Dipakai untuk konstanta gorm.ErrRecordNotFound
)

// CreateUserInput menampung data JSON saat admin membuat akun user baru (POST /admin/users)
type CreateUserInput struct {
	Nama     string `json:"nama"`      // Nama lengkap user (wajib)
	Email    string `json:"email"`     // Email unik untuk login (wajib)
	Password string `json:"password"`  // Password awal user, minimal 6 karakter (wajib)
	Role     string `json:"role"`      // Opsional: "user" atau "admin" (default: "user")
	IsActive *bool  `json:"is_active"` // Pointer (*) supaya bisa membedakan "tidak dikirim" (nil) vs dikirim false
}

// UpdateUserInput menampung data JSON saat admin mengubah akun user (PUT /admin/users/:id)
// Semua field memakai pointer (*) agar admin bisa mengubah sebagian field saja tanpa menimpa field lain
type UpdateUserInput struct {
	Nama     *string `json:"nama"`      // Opsional: nama baru
	Email    *string `json:"email"`     // Opsional: email baru
	Password *string `json:"password"`  // Opsional: diisi hanya jika admin ingin reset password user
	Role     *string `json:"role"`      // Opsional: "user" atau "admin"
	IsActive *bool   `json:"is_active"` // Opsional: true (aktif) atau false (nonaktifkan akun)
}

// isValidEmail memeriksa format email secara sederhana menggunakan paket bawaan net/mail
func isValidEmail(email string) bool {
	addr, err := mail.ParseAddress(email)    // Periksa apakah teks sesuai struktur alamat email
	if err != nil || addr.Address != email { // Tolak jika format salah atau mengandung nama tampilan seperti "Budi <a@b.com>"
		return false // Format email tidak valid
	}
	parts := strings.Split(email, "@")                    // Pisahkan bagian lokal dan bagian domain di tanda "@"
	return len(parts) == 2 && strings.Contains(parts[1], ".") // Pastikan ada tepat 1 "@" dan domain punya titik (contoh: .local / .com)
}

// parseUserIDParam mengambil dan memvalidasi parameter ":id" dari URL menjadi angka uint positif
func parseUserIDParam(c *gin.Context) (uint, bool) {
	idStr := strings.TrimSpace(c.Param("id"))         // Ambil nilai ":id" dari URL lalu buang spasi
	id64, err := strconv.ParseUint(idStr, 10, 64)     // Ubah teks ke angka positif basis 10 (desimal)
	if err != nil || id64 == 0 {                      // Tolak jika bukan angka atau nilainya 0
		c.JSON(http.StatusBadRequest, gin.H{"pesan": "ID user tidak valid"}) // Kirim error 400
		return 0, false                                                      // Beri tanda gagal ke pemanggil
	}
	return uint(id64), true // Kembalikan ID bertipe uint dan tanda berhasil
}

// GetAdminUsers menampilkan daftar seluruh user aktif (GET /admin/users)
// Mendukung filter query opsional: ?q=kata_kunci, ?role=user|admin, ?is_active=true|false
func GetAdminUsers(c *gin.Context) {
	query := config.DB.Model(&models.User{}) // Mulai query ke tabel users (akun soft-deleted otomatis tidak ikut)

	// Filter pencarian berdasarkan nama atau email jika query ?q= diisi
	q := strings.TrimSpace(c.Query("q")) // Ambil parameter ?q= dari URL
	if q != "" {                         // Jika tidak kosong
		like := "%" + q + "%"                                        // Tambahkan wildcard "%" agar cocok di awal/tengah/akhir kata
		query = query.Where("nama LIKE ? OR email LIKE ?", like, like) // Cari yang nama atau email-nya mengandung kata kunci
	}

	// Filter berdasarkan role jika query ?role= diisi
	role := strings.ToLower(strings.TrimSpace(c.Query("role"))) // Ambil parameter ?role= lalu ubah ke huruf kecil
	if role != "" {                                             // Jika parameter dikirim
		if role != "admin" && role != "user" { // Validasi nilai role yang diizinkan
			c.JSON(http.StatusBadRequest, gin.H{"pesan": "Filter role hanya boleh 'admin' atau 'user'"}) // Kirim error 400
			return                                                                                       // Hentikan fungsi
		}
		query = query.Where("role = ?", role) // Terapkan filter role pada query
	}

	// Filter berdasarkan status aktif jika query ?is_active= diisi
	isActiveStr := strings.ToLower(strings.TrimSpace(c.Query("is_active"))) // Ambil parameter ?is_active=
	if isActiveStr != "" {                                                  // Jika parameter dikirim
		switch isActiveStr {
		case "true": // Jika ingin lihat akun aktif saja
			query = query.Where("is_active = ?", true) // Filter is_active = true
		case "false": // Jika ingin lihat akun nonaktif saja
			query = query.Where("is_active = ?", false) // Filter is_active = false
		default: // Jika diisi selain true/false
			c.JSON(http.StatusBadRequest, gin.H{"pesan": "Filter is_active hanya boleh 'true' atau 'false'"}) // Kirim error 400
			return                                                                                            // Hentikan fungsi
		}
	}

	var users []models.User                                           // Siapkan slice kosong untuk menampung hasil query
	if err := query.Order("id desc").Find(&users).Error; err != nil { // Jalankan SELECT diurutkan dari user terbaru (ID terbesar)
		c.JSON(http.StatusInternalServerError, gin.H{"pesan": "Gagal mengambil data user"}) // Kirim error 500
		return                                                                              // Hentikan fungsi
	}

	// Kembalikan total dan daftar user (kolom Password & DeletedAt otomatis disembunyikan tag json:"-")
	c.JSON(http.StatusOK, gin.H{
		"total": len(users), // Jumlah user yang cocok dengan filter
		"data":  users,      // Array data user
	})
}

// GetAdminUserByID mengambil detail 1 user berdasarkan ID (GET /admin/users/:id)
func GetAdminUserByID(c *gin.Context) {
	id, ok := parseUserIDParam(c) // Ambil dan validasi ":id" dari URL
	if !ok {                      // Jika tidak valid, respons 400 sudah dikirim di dalam helper
		return // Hentikan fungsi
	}

	var user models.User                                     // Siapkan wadah data user
	if err := config.DB.First(&user, id).Error; err != nil { // Cari user berdasarkan ID (akun soft-deleted otomatis tidak ketemu)
		if errors.Is(err, gorm.ErrRecordNotFound) { // Jika ID tidak ditemukan
			c.JSON(http.StatusNotFound, gin.H{"pesan": "User tidak ditemukan"}) // Kirim error 404
			return                                                              // Hentikan fungsi
		}
		c.JSON(http.StatusInternalServerError, gin.H{"pesan": "Gagal mengambil detail user"}) // Kirim error 500
		return                                                                                // Hentikan fungsi
	}

	c.JSON(http.StatusOK, gin.H{"data": user}) // Kirim detail user
}

// CreateAdminUser mendaftarkan akun user baru khusus oleh admin (POST /admin/users)
func CreateAdminUser(c *gin.Context) {
	var input CreateUserInput                        // Siapkan wadah JSON input user baru
	if err := c.ShouldBindJSON(&input); err != nil { // Ubah body JSON menjadi struct CreateUserInput
		c.JSON(http.StatusBadRequest, gin.H{"pesan": "Format data tidak valid"}) // Kirim error 400
		return                                                                   // Hentikan fungsi
	}

	input.Nama = strings.TrimSpace(input.Nama)                    // Rapikan spasi di awal/akhir nama
	input.Email = strings.ToLower(strings.TrimSpace(input.Email)) // Samakan email ke huruf kecil & tanpa spasi pinggir

	if input.Nama == "" || input.Email == "" || input.Password == "" { // Pastikan 3 kolom wajib terisi
		c.JSON(http.StatusBadRequest, gin.H{"pesan": "Nama, email, dan password wajib diisi"}) // Kirim error 400
		return                                                                                 // Hentikan fungsi
	}
	if !isValidEmail(input.Email) { // Cek format email
		c.JSON(http.StatusBadRequest, gin.H{"pesan": "Format email tidak valid"}) // Kirim error 400
		return                                                                    // Hentikan fungsi
	}
	if len(input.Password) < 6 { // Minimal panjang password 6 karakter
		c.JSON(http.StatusBadRequest, gin.H{"pesan": "Password minimal 6 karakter"}) // Kirim error 400
		return                                                                       // Hentikan fungsi
	}

	role := strings.ToLower(strings.TrimSpace(input.Role)) // Rapikan input role
	if role == "" {                                        // Jika admin tidak mengisi role
		role = "user" // Default menjadi user biasa
	}
	if role != "user" && role != "admin" { // Pastikan role hanya salah satu dari dua pilihan sah
		c.JSON(http.StatusBadRequest, gin.H{"pesan": "Role hanya boleh 'user' atau 'admin'"}) // Kirim error 400
		return                                                                                // Hentikan fungsi
	}

	isActive := true            // Default akun baru langsung aktif
	if input.IsActive != nil {  // Jika admin secara eksplisit mengirim field is_active
		isActive = *input.IsActive // Pakai nilai boolean yang dikirim admin
	}

	// Cek apakah email sudah pernah dipakai (Unscoped agar akun soft-deleted juga terdeteksi & tidak bentrok uniqueIndex)
	var existing models.User                                                    // Wadah pengecekan duplikat email
	err := config.DB.Unscoped().Where("email = ?", input.Email).First(&existing).Error // Cari termasuk baris soft-deleted
	if err == nil {                                                             // Jika ditemukan akun dengan email yang sama
		if existing.DeletedAt.Valid { // Jika akun tersebut dulunya sudah dihapus (soft delete)
			c.JSON(http.StatusConflict, gin.H{"pesan": "Email pernah dipakai oleh akun yang sudah dihapus, gunakan email lain"}) // Kirim error 409
			return                                                                                                               // Hentikan fungsi
		}
		c.JSON(http.StatusConflict, gin.H{"pesan": "Email sudah terdaftar"}) // Jika masih aktif, kirim error 409
		return                                                               // Hentikan fungsi
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) { // Jika error bukan karena "tidak ketemu" (misal DB putus)
		c.JSON(http.StatusInternalServerError, gin.H{"pesan": "Gagal memeriksa email"}) // Kirim error 500
		return                                                                          // Hentikan fungsi
	}

	// Acak (hash) password memakai bcrypt sebelum masuk ke MySQL
	hashed, err := bcrypt.GenerateFromPassword([]byte(input.Password), bcrypt.DefaultCost)
	if err != nil { // Jika gagal mengenkripsi password
		c.JSON(http.StatusInternalServerError, gin.H{"pesan": "Gagal mengenkripsi password"}) // Kirim error 500
		return                                                                                // Hentikan fungsi
	}

	// Susun struct User baru (IsActive diisi true dulu agar tidak tertukar default:true milik GORM)
	user := models.User{
		Nama:     input.Nama,     // Nama lengkap user
		Email:    input.Email,    // Email huruf kecil
		Password: string(hashed), // Password ter-hash bcrypt
		Role:     role,           // "user" atau "admin"
		IsActive: true,           // Diisi true saat INSERT pertama
	}

	if err := config.DB.Create(&user).Error; err != nil { // Simpan baris user baru ke MySQL
		c.JSON(http.StatusInternalServerError, gin.H{"pesan": "Gagal membuat akun user"}) // Kirim error 500
		return                                                                            // Hentikan fungsi
	}

	// Jika admin memang sengaja membuat akun langsung nonaktif (is_active: false), perbarui lewat Update eksplisit
	// (Karena tag gorm:"default:true" membuat nilai false saat Create sering diabaikan GORM)
	if !isActive {
		if err := config.DB.Model(&user).Update("is_active", false).Error; err != nil { // Ubah kolom is_active menjadi false
			c.JSON(http.StatusInternalServerError, gin.H{"pesan": "Akun terbuat, namun gagal menonaktifkan statusnya"}) // Kirim error 500
			return                                                                                                      // Hentikan fungsi
		}
		user.IsActive = false // Samakan isi variabel response dengan database
	}

	c.JSON(http.StatusCreated, gin.H{ // Kirim status 201 Created
		"pesan": "Akun user berhasil dibuat", // Pesan sukses
		"data":  user,                        // Data akun baru (tanpa password)
	})
}

// UpdateAdminUser mengubah data user, role, status aktif, atau reset password (PUT /admin/users/:id)
func UpdateAdminUser(c *gin.Context) {
	id, ok := parseUserIDParam(c) // Ambil dan validasi ":id" dari URL
	if !ok {                      // Jika ID tidak valid
		return // Hentikan fungsi
	}

	currentIDVal, exists := c.Get("user_id") // Ambil ID admin yang sedang login dari AuthMiddleware
	if !exists {                             // Jika sesi login tidak ditemukan
		c.JSON(http.StatusUnauthorized, gin.H{"pesan": "User belum login"}) // Kirim error 401
		return                                                              // Hentikan fungsi
	}
	currentAdminID := currentIDVal.(uint) // Konversi ID admin menjadi uint

	var user models.User                                     // Siapkan wadah data user target
	if err := config.DB.First(&user, id).Error; err != nil { // Cari user yang akan diubah
		if errors.Is(err, gorm.ErrRecordNotFound) { // Jika tidak ada
			c.JSON(http.StatusNotFound, gin.H{"pesan": "User tidak ditemukan"}) // Kirim error 404
			return                                                              // Hentikan fungsi
		}
		c.JSON(http.StatusInternalServerError, gin.H{"pesan": "Gagal memeriksa data user"}) // Kirim error 500
		return                                                                              // Hentikan fungsi
	}

	var input UpdateUserInput                        // Siapkan wadah JSON perubahan
	if err := c.ShouldBindJSON(&input); err != nil { // Ubah JSON body menjadi struct UpdateUserInput
		c.JSON(http.StatusBadRequest, gin.H{"pesan": "Format data tidak valid"}) // Kirim error 400
		return                                                                   // Hentikan fungsi
	}

	// Pakai map[string]interface{} agar GORM mau menyimpan nilai false pada kolom is_active (bukan diabaikan)
	updates := map[string]interface{}{} // Wadah kolom yang benar-benar akan diubah

	if input.Nama != nil { // Jika admin mengirim field "nama"
		nama := strings.TrimSpace(*input.Nama) // Ambil teks dan rapikan spasi
		if nama == "" {                        // Nama tidak boleh dikosongkan
			c.JSON(http.StatusBadRequest, gin.H{"pesan": "Nama tidak boleh kosong"}) // Kirim error 400
			return                                                                   // Hentikan fungsi
		}
		updates["nama"] = nama // Masukkan ke daftar perubahan
	}

	if input.Email != nil { // Jika admin mengirim field "email"
		email := strings.ToLower(strings.TrimSpace(*input.Email)) // Huruf kecil & tanpa spasi pinggir
		if !isValidEmail(email) {                                 // Cek format email
			c.JSON(http.StatusBadRequest, gin.H{"pesan": "Format email tidak valid"}) // Kirim error 400
			return                                                                    // Hentikan fungsi
		}
		// Cek apakah email sudah dipakai akun LAIN (id <> user.ID agar email sendiri tidak dianggap bentrok)
		var other models.User                                                                        // Wadah pengecekan email lain
		err := config.DB.Unscoped().Where("email = ? AND id <> ?", email, user.ID).First(&other).Error // Cek termasuk soft-deleted
		if err == nil {                                                                              // Jika dipakai akun lain
			c.JSON(http.StatusConflict, gin.H{"pesan": "Email sudah digunakan oleh akun lain"}) // Kirim error 409
			return                                                                              // Hentikan fungsi
		}
		if !errors.Is(err, gorm.ErrRecordNotFound) { // Error database lain
			c.JSON(http.StatusInternalServerError, gin.H{"pesan": "Gagal memeriksa email"}) // Kirim error 500
			return                                                                          // Hentikan fungsi
		}
		updates["email"] = email // Masukkan ke daftar perubahan
	}

	if input.Role != nil { // Jika admin mengirim field "role"
		role := strings.ToLower(strings.TrimSpace(*input.Role)) // Rapikan input role
		if role != "admin" && role != "user" {                  // Validasi pilihan role
			c.JSON(http.StatusBadRequest, gin.H{"pesan": "Role hanya boleh 'admin' atau 'user'"}) // Kirim error 400
			return                                                                                // Hentikan fungsi
		}
		// Cegah admin menurunkan hak akses akunnya sendiri supaya tidak terkunci di luar panel admin
		if user.ID == currentAdminID && role != "admin" {
			c.JSON(http.StatusBadRequest, gin.H{"pesan": "Tidak dapat menurunkan role akun admin yang sedang dipakai"}) // Kirim error 400
			return                                                                                                      // Hentikan fungsi
		}
		updates["role"] = role // Masukkan ke daftar perubahan
	}

	if input.IsActive != nil { // Jika admin mengirim field "is_active"
		// Cegah admin menonaktifkan akunnya sendiri supaya tidak terkunci keluar
		if user.ID == currentAdminID && !*input.IsActive {
			c.JSON(http.StatusBadRequest, gin.H{"pesan": "Tidak dapat menonaktifkan akun admin yang sedang dipakai"}) // Kirim error 400
			return                                                                                                    // Hentikan fungsi
		}
		updates["is_active"] = *input.IsActive // Masukkan boolean true/false ke daftar perubahan
	}

	if input.Password != nil && *input.Password != "" { // Jika admin mengirim password baru tidak kosong (reset password)
		if len(*input.Password) < 6 { // Minimal 6 karakter
			c.JSON(http.StatusBadRequest, gin.H{"pesan": "Password baru minimal 6 karakter"}) // Kirim error 400
			return                                                                            // Hentikan fungsi
		}
		hashed, err := bcrypt.GenerateFromPassword([]byte(*input.Password), bcrypt.DefaultCost) // Acak password baru
		if err != nil {                                                                         // Jika proses hash gagal
			c.JSON(http.StatusInternalServerError, gin.H{"pesan": "Gagal mengenkripsi password baru"}) // Kirim error 500
			return                                                                                     // Hentikan fungsi
		}
		updates["password"] = string(hashed) // Masukkan password ter-hash ke daftar perubahan
	}

	if len(updates) == 0 { // Jika tidak ada satu pun field perubahan yang dikirim
		c.JSON(http.StatusBadRequest, gin.H{"pesan": "Tidak ada data yang diubah"}) // Kirim error 400
		return                                                                      // Hentikan fungsi
	}

	if err := config.DB.Model(&user).Updates(updates).Error; err != nil { // Simpan perubahan ke MySQL (hanya kolom di map updates)
		c.JSON(http.StatusInternalServerError, gin.H{"pesan": "Gagal memperbarui data user"}) // Kirim error 500
		return                                                                                // Hentikan fungsi
	}

	// Muat ulang data user terbaru dari DB agar respons JSON menampilkan hasil akhir yang akurat
	if err := config.DB.First(&user, user.ID).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"pesan": "Data diperbarui, namun gagal memuat ulang profil user"}) // Kirim error 500
		return                                                                                                            // Hentikan fungsi
	}

	c.JSON(http.StatusOK, gin.H{ // Kirim status 200 OK
		"pesan": "Data user berhasil diperbarui", // Pesan sukses
		"data":  user,                            // Data user terbaru (tanpa password)
	})
}

// DeleteAdminUser menghapus akun user secara soft-delete (DELETE /admin/users/:id)
// Riwayat absen user tetap utuh di tabel absen karena baris users hanya diisi kolom deleted_at
func DeleteAdminUser(c *gin.Context) {
	id, ok := parseUserIDParam(c) // Ambil dan validasi ":id" dari URL
	if !ok {                      // Jika ID tidak valid
		return // Hentikan fungsi
	}

	currentIDVal, exists := c.Get("user_id") // Ambil ID admin yang sedang login
	if !exists {                             // Jika sesi login tidak ditemukan
		c.JSON(http.StatusUnauthorized, gin.H{"pesan": "User belum login"}) // Kirim error 401
		return                                                              // Hentikan fungsi
	}
	currentAdminID := currentIDVal.(uint) // Konversi menjadi uint

	if id == currentAdminID { // Cegah admin menghapus akunnya sendiri
		c.JSON(http.StatusBadRequest, gin.H{"pesan": "Tidak dapat menghapus akun admin yang sedang dipakai"}) // Kirim error 400
		return                                                                                                // Hentikan fungsi
	}

	var user models.User                                     // Siapkan wadah data user target
	if err := config.DB.First(&user, id).Error; err != nil { // Cari user aktif berdasarkan ID
		if errors.Is(err, gorm.ErrRecordNotFound) { // Jika tidak ada atau sudah terhapus sebelumnya
			c.JSON(http.StatusNotFound, gin.H{"pesan": "User tidak ditemukan"}) // Kirim error 404
			return                                                              // Hentikan fungsi
		}
		c.JSON(http.StatusInternalServerError, gin.H{"pesan": "Gagal memeriksa data user"}) // Kirim error 500
		return                                                                              // Hentikan fungsi
	}

	// Karena models.User memiliki kolom DeletedAt (gorm.DeletedAt), Delete() otomatis melakukan SOFT DELETE
	if err := config.DB.Delete(&user).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"pesan": "Gagal menghapus user"}) // Kirim error 500
		return                                                                         // Hentikan fungsi
	}

	c.JSON(http.StatusOK, gin.H{ // Kirim status 200 OK
		"pesan": "Akun user berhasil dihapus (soft delete)", // Pesan sukses
	})
}