package handlers // Menandakan file ini berada di folder/package "handlers"

import (
	"errors"         // Dipakai untuk mengecek jenis error (errors.Is) dan membuat error baru (errors.New)
	"fmt"            // Dipakai untuk merangkai nama file unik dengan fmt.Sprintf
	"io"             // Dipakai untuk konstanta io.EOF saat membaca 512 byte pertama file gambar
	"mime/multipart" // Dipakai untuk tipe data *multipart.FileHeader (file yang diunggah)
	"net/http"       // Dipakai untuk konstanta status HTTP dan http.DetectContentType
	"os"             // Dipakai untuk membuat folder uploads/ (os.MkdirAll) dan hapus file jika DB gagal (os.Remove)
	"path/filepath"  // Dipakai untuk mengambil ekstensi file, menggabungkan path, dan merapikan slash (ToSlash)
	"strings"        // Dipakai untuk mengubah ekstensi menjadi huruf kecil (ToLower)
	"time"           // Dipakai untuk membuat timestamp unik (UnixNano) pada nama file

	"absen-api/config" // Mengakses koneksi database config.DB
	"absen-api/models" // Mengakses cetakan struct Absen

	"github.com/gin-gonic/gin" // Framework Gin untuk membaca request & mengirim response JSON
	"gorm.io/gorm"             // Dipakai untuk konstanta gorm.ErrRecordNotFound
)

// simpanFileSelfie memvalidasi ukuran, ekstensi, dan isi asli gambar, lalu menyimpannya ke folder uploads/
// Fungsi ini dimulai huruf kecil karena hanya dipakai internal di dalam package handlers
func simpanFileSelfie(c *gin.Context, file *multipart.FileHeader, prefix string) (string, error) {
	const maxSize = 5 << 20 // Batas ukuran file maksimal 5 MB (5 * 1024 * 1024 byte)
	if file.Size == 0 {     // Tolak jika file kosong (0 byte)
		return "", errors.New("File foto kosong, silakan ambil ulang foto")
	}
	if file.Size > maxSize { // Tolak jika ukuran file melebihi 5 MB
		return "", errors.New("Ukuran foto maksimal 5 MB")
	}

	// Cek ekstensi nama file (diubah ke huruf kecil dulu agar ".JPG" dan ".jpg" dianggap sama)
	ext := strings.ToLower(filepath.Ext(file.Filename))
	allowedExt := map[string]bool{ // Daftar ekstensi gambar yang diizinkan
		".jpg":  true,
		".jpeg": true,
		".png":  true,
		".webp": true,
	}
	if !allowedExt[ext] { // Jika ekstensi tidak ada di daftar yang diizinkan
		return "", errors.New("Format file tidak didukung. Gunakan JPG, JPEG, PNG, atau WEBP")
	}

	// Buka file sementara untuk memeriksa tipe isi aslinya (mencegah file .exe/.php disamarkan jadi .jpg)
	src, err := file.Open()
	if err != nil {
		return "", errors.New("Gagal membaca file foto yang dikirim")
	}
	defer src.Close() // Pastikan file selalu ditutup otomatis saat fungsi selesai

	headerBytes := make([]byte, 512) // Siapkan wadah 512 byte pertama untuk mendeteksi format asli file
	n, err := src.Read(headerBytes)  // Baca maksimal 512 byte awal file
	if err != nil && !errors.Is(err, io.EOF) {
		return "", errors.New("Gagal memeriksa isi file foto")
	}
	mimeType := http.DetectContentType(headerBytes[:n]) // Deteksi MIME type asli dari isi byte file
	allowedMime := map[string]bool{                     // Daftar MIME type gambar yang sah
		"image/jpeg": true,
		"image/png":  true,
		"image/webp": true,
	}
	if !allowedMime[mimeType] { // Tolak jika isi file ternyata bukan gambar valid
		return "", errors.New("Isi file bukan gambar valid (hanya JPEG, PNG, atau WEBP)")
	}

	// Pastikan folder uploads/ tersedia (otomatis dibuat jika belum ada)
	uploadDir := "uploads"
	if err := os.MkdirAll(uploadDir, 0755); err != nil { // Izin standar folder: pemilik bisa tulis, lain bisa baca
		return "", errors.New("Gagal membuat folder penyimpanan uploads")
	}

	// Buat nama file unik memakai timestamp nanodetik agar tidak saling menimpa walau di detik yang sama
	namaFile := fmt.Sprintf("%s_%d%s", prefix, time.Now().UnixNano(), ext)
	pathSimpan := filepath.Join(uploadDir, namaFile) // Gabungkan folder dan nama file (otomatis sesuai OS)

	// Simpan file foto ke dalam folder uploads/
	if err := c.SaveUploadedFile(file, pathSimpan); err != nil {
		return "", errors.New("Gagal menyimpan foto selfie ke server")
	}

	// Ubah pemisah Windows "\" menjadi "/" agar path foto selalu rapi di URL browser & lintas OS
	return filepath.ToSlash(pathSimpan), nil
}

// UploadFotoSelfie mengunggah/memperbarui foto bukti pada data absen tertentu (POST /absen/:id/foto)
func UploadFotoSelfie(c *gin.Context) {
	id := c.Param("id") // Ambil ID absen dari parameter URL

	userIDVal, exists := c.Get("user_id") // Ambil user_id pemilik token dari AuthMiddleware
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"pesan": "User belum login"})
		return
	}
	userID := userIDVal.(uint) // Konversi user_id ke tipe uint

	roleVal, _ := c.Get("user_role") // Ambil role user dari AuthMiddleware
	role, _ := roleVal.(string)      // Konversi role ke tipe string

	// 1. Cari data absen berdasarkan ID
	var absen models.Absen
	if err := config.DB.First(&absen, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"pesan": "Data absen tidak ditemukan"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"pesan": "Gagal memeriksa data absen"})
		return
	}

	// 2. Pastikan hanya pemilik data absen atau admin yang boleh mengganti foto bukti
	isPemilik := absen.UserID != nil && *absen.UserID == userID
	if !isPemilik && role != "admin" {
		c.JSON(http.StatusForbidden, gin.H{"pesan": "Akses ditolak: Anda hanya boleh mengunggah foto untuk absen milik sendiri"})
		return
	}

	// 3. Pastikan request mengirim file dengan key "foto" lewat form-data
	file, err := c.FormFile("foto")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"pesan": "File foto wajib dikirim dengan key 'foto'"})
		return
	}

	// 4. Validasi & simpan foto memakai helper simpanFileSelfie
	prefix := fmt.Sprintf("selfie_absen_%d", absen.ID)
	pathFoto, err := simpanFileSelfie(c, file, prefix)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"pesan": err.Error()})
		return
	}

	// 5. Simpan path foto baru ke kolom foto_bukti (update 1 kolom agar kolom lain tidak berubah)
	if err := config.DB.Model(&absen).Update("foto_bukti", pathFoto).Error; err != nil {
		_ = os.Remove(pathFoto) // Hapus file yang baru disimpan supaya tidak menjadi file sampah di server
		c.JSON(http.StatusInternalServerError, gin.H{"pesan": "Gagal menyimpan path foto ke database"})
		return
	}

	absen.FotoBukti = pathFoto // Perbarui struct sebelum dikembalikan dalam response JSON
	c.JSON(http.StatusOK, gin.H{
		"pesan": "Foto selfie berhasil disimpan",
		"data":  absen,
	})
}