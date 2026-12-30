package handlers // Menandakan file ini berada di folder/package "handlers"

import (
	"errors"         // Dipakai untuk mengecek jenis error dengan errors.Is(...)
	"fmt"            // Dipakai untuk menyusun teks durasi dan prefix nama file foto
	"io"             // Dipakai untuk mengenali body JSON kosong (io.EOF)
	"mime/multipart" // Dipakai untuk tipe data *multipart.FileHeader saat kirim foto di clock-in
	"net/http"       // Dipakai untuk konstanta status HTTP dan http.ErrMissingFile
	"os"             // Dipakai untuk membaca REQUIRE_SELFIE dari .env dan menghapus file jika DB gagal
	"strings"        // Dipakai untuk merapikan teks dan mengecek jenis Content-Type
	"time"           // Dipakai untuk menghitung jam masuk, batas terlambat 08:00, dan durasi kerja

	"absen-api/config" // Mengakses koneksi database config.DB
	"absen-api/models" // Mengakses cetakan struct User dan Absen

	"github.com/gin-gonic/gin" // Framework Gin untuk membaca request & mengirim response JSON
	"gorm.io/gorm"             // Dipakai untuk konstanta gorm.ErrRecordNotFound
)

// ClockInInput menampung input saat clock-in (baik lewat JSON maupun form-data)
type ClockInInput struct {
	Alasan      string `json:"alasan"`       // Wajib diisi jika clock-in lewat jam 08:00:00
	LokasiKerja string `json:"lokasi_kerja"` // Opsional: misal "WFO Kantor", "WFH", atau lokasi lapangan
	Catatan     string `json:"catatan"`      // Opsional: catatan aktivitas atau keterangan masuk
}

// ClockOutInput menampung input opsional saat clock-out
type ClockOutInput struct {
	LokasiKerja string `json:"lokasi_kerja"` // Opsional: memperbarui lokasi kerja jika berubah
	Catatan     string `json:"catatan"`      // Opsional: catatan pulang / hasil kerja hari ini
}

// ClockIn mencatat absen masuk hari ini (POST /absen/clock-in)
// Mendukung multipart/form-data (foto + teks sekaligus) maupun JSON (jika REQUIRE_SELFIE=false)
func ClockIn(c *gin.Context) {
	userIDVal, exists := c.Get("user_id") // Ambil user_id yang dititipkan AuthMiddleware
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"pesan": "User belum login"})
		return
	}
	userID := userIDVal.(uint) // Konversi ke uint

	// 1. Pastikan data akun user masih ada
	var user models.User
	if err := config.DB.First(&user, userID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"pesan": "Akun user tidak ditemukan"})
		return
	}

	now := time.Now()                      // Ambil waktu sekarang (server)
	tanggalHariIni := now.Format("2006-01-02") // Format tanggal standar YYYY-MM-DD

	// 2. Cek apakah user sudah punya catatan absen/izin pada hari ini (validasi sebelum simpan file!)
	var existing models.Absen
	err := config.DB.Where("user_id = ? AND tanggal = ?", user.ID, tanggalHariIni).First(&existing).Error
	if err == nil { // err == nil artinya baris absen hari ini SUDAH ADA
		c.JSON(http.StatusConflict, gin.H{
			"pesan": "Anda sudah memiliki catatan absen atau izin hari ini",
			"data":  existing,
		})
		return
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) { // Error selain "data tidak ditemukan"
		c.JSON(http.StatusInternalServerError, gin.H{"pesan": "Gagal memeriksa absen hari ini"})
		return
	}

	// 3. Baca input sesuai format request: multipart/form-data atau JSON
	var input ClockInInput
	var fileFoto *multipart.FileHeader // Wadah file foto jika dikirim lewat form-data
	contentType := strings.ToLower(c.ContentType())

	if strings.HasPrefix(contentType, "multipart/form-data") { // Jika dikirim lewat form-data (termasuk kamera langsung)
		input.Alasan = c.PostForm("alasan")             // Ambil field teks "alasan"
		input.LokasiKerja = c.PostForm("lokasi_kerja")  // Ambil field opsional "lokasi_kerja"
		input.Catatan = c.PostForm("catatan")           // Ambil field opsional "catatan"

		file, fileErr := c.FormFile("foto") // Coba ambil file dari key "foto"
		if fileErr == nil {
			fileFoto = file // Simpan header file untuk divalidasi & disimpan di bawah
		} else if !errors.Is(fileErr, http.ErrMissingFile) { // Jika error bukan sekadar "foto tidak dikirim"
			c.JSON(http.StatusBadRequest, gin.H{"pesan": "Gagal membaca file foto yang dikirim"})
			return
		}
	} else { // Jika dikirim sebagai application/json (atau body kosong)
		if err := c.ShouldBindJSON(&input); err != nil && !errors.Is(err, io.EOF) {
			c.JSON(http.StatusBadRequest, gin.H{"pesan": "Format data JSON tidak valid"})
			return
		}
	}

	// Rapikan spasi di awal dan akhir setiap teks input
	input.Alasan = strings.TrimSpace(input.Alasan)
	input.LokasiKerja = strings.TrimSpace(input.LokasiKerja)
	input.Catatan = strings.TrimSpace(input.Catatan)

	// 4. Cek batas jam masuk (08:00:00 waktu lokal server)
	batasMasuk := time.Date(now.Year(), now.Month(), now.Day(), 8, 0, 0, 0, now.Location())
	terlambat := now.After(batasMasuk) // true jika clock-in melewati pukul 08:00:00
	status := "Hadir"                  // Status default jika tepat waktu
	if terlambat {
		status = "Terlambat" // Ubah status menjadi "Terlambat"
		if input.Alasan == "" {
			c.JSON(http.StatusBadRequest, gin.H{"pesan": "Anda terlambat (lewat jam 08:00). Alasan keterlambatan wajib diisi"})
			return
		}
	}

	// 5. Cek aturan REQUIRE_SELFIE dari file .env (true = wajib menyertakan foto selfie)
	wajibSelfie := strings.EqualFold(strings.TrimSpace(os.Getenv("REQUIRE_SELFIE")), "true")
	if wajibSelfie && fileFoto == nil {
		c.JSON(http.StatusBadRequest, gin.H{"pesan": "Foto selfie wajib diambil dari kamera saat clock-in"})
		return
	}

	// 6. Jika ada foto yang dikirim, validasi & simpan ke folder uploads/
	pathFoto := ""
	if fileFoto != nil {
		prefix := fmt.Sprintf("selfie_user_%d", user.ID)
		savedPath, err := simpanFileSelfie(c, fileFoto, prefix)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"pesan": err.Error()})
			return
		}
		pathFoto = savedPath // Sudah berformat forward slash "uploads/selfie_..."
	}

	// 7. Susun data absen baru lalu simpan ke database MySQL
	userIDCopy := user.ID
	absen := models.Absen{
		UserID:      &userIDCopy,       // Relasi ke ID user yang login
		Nama:        user.Nama,         // Nama pemilik akun
		Tanggal:     tanggalHariIni,    // Tanggal hari ini (YYYY-MM-DD)
		Status:      status,            // "Hadir" atau "Terlambat"
		ClockIn:     &now,              // Waktu masuk sekarang
		Terlambat:   terlambat,         // Penanda true/false
		Alasan:      input.Alasan,      // Alasan keterlambatan (kosong jika tepat waktu)
		LokasiKerja: input.LokasiKerja, // Opsional
		Catatan:     input.Catatan,     // Opsional
		FotoBukti:   pathFoto,          // Path foto selfie (atau kosong jika REQUIRE_SELFIE=false dan tidak kirim foto)
	}

	if err := config.DB.Create(&absen).Error; err != nil {
		if pathFoto != "" {
			_ = os.Remove(pathFoto) // Jika gagal simpan ke DB, hapus file foto agar tidak tertinggal jadi sampah
		}
		c.JSON(http.StatusInternalServerError, gin.H{"pesan": "Gagal menyimpan data clock-in"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"pesan": "Clock-in berhasil",
		"data":  absen,
	})
}

// ClockOut mencatat absen pulang hari ini dan menghitung durasi kerja (POST /absen/clock-out)
func ClockOut(c *gin.Context) {
	userIDVal, exists := c.Get("user_id") // Ambil user_id yang dititipkan AuthMiddleware
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"pesan": "User belum login"})
		return
	}
	userID := userIDVal.(uint) // Konversi ke uint

	// Baca input opsional (lokasi_kerja / catatan pulang); abaikan jika body JSON kosong
	var input ClockOutInput
	if err := c.ShouldBindJSON(&input); err != nil && !errors.Is(err, io.EOF) {
		c.JSON(http.StatusBadRequest, gin.H{"pesan": "Format data JSON tidak valid"})
		return
	}
	input.LokasiKerja = strings.TrimSpace(input.LokasiKerja)
	input.Catatan = strings.TrimSpace(input.Catatan)

	now := time.Now()                          // Ambil waktu pulang sekarang
	tanggalHariIni := now.Format("2006-01-02") // Tanggal hari ini

	// 1. Cari data absen hari ini milik user yang sedang login
	var absen models.Absen
	if err := config.DB.Where("user_id = ? AND tanggal = ?", userID, tanggalHariIni).First(&absen).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"pesan": "Belum ada data clock-in hari ini"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"pesan": "Gagal memeriksa data absen"})
		return
	}

	// 2. Cegah clock-out jika catatan hari ini berupa Izin/Sakit (tanpa clock_in)
	if absen.ClockIn == nil {
		c.JSON(http.StatusBadRequest, gin.H{"pesan": "Tidak bisa clock-out karena hari ini tidak ada catatan clock-in"})
		return
	}

	// 3. Cegah clock-out dua kali di hari yang sama
	if absen.ClockOut != nil {
		c.JSON(http.StatusConflict, gin.H{
			"pesan": "Anda sudah clock-out hari ini",
			"data":  absen,
		})
		return
	}

	// 4. Hitung total durasi kerja dalam menit, lalu format ke teks jam & menit
	durasiMenit := int(now.Sub(*absen.ClockIn).Minutes())
	if durasiMenit < 0 { // Jaga-jaga jika jam sistem berubah mundur
		durasiMenit = 0
	}
	jam := durasiMenit / 60   // Bagi bulat untuk mendapatkan jumlah jam
	menit := durasiMenit % 60 // Sisa bagi untuk mendapatkan jumlah menit

	absen.ClockOut = &now                                      // Isi jam pulang
	absen.DurasiMenit = durasiMenit                            // Simpan durasi dalam menit
	absen.DurasiTeks = fmt.Sprintf("%d jam %d menit", jam, menit) // Format teks ramah baca

	// Jika lokasi kerja diisi saat pulang dan sebelumnya kosong (atau berubah), perbarui nilainya
	if input.LokasiKerja != "" {
		absen.LokasiKerja = input.LokasiKerja
	}
	// Jika catatan pulang diisi, gabungkan dengan catatan pagi agar catatan awal tidak hilang
	if input.Catatan != "" {
		if absen.Catatan == "" {
			absen.Catatan = input.Catatan
		} else {
			absen.Catatan = absen.Catatan + " | Pulang: " + input.Catatan
		}
	}

	// Omit("CreatedAt") agar waktu pembuatan data tidak tertimpa saat Save
	if err := config.DB.Omit("CreatedAt").Save(&absen).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"pesan": "Gagal menyimpan data clock-out"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"pesan": "Clock-out berhasil",
		"data":  absen,
	})
}

// GetMyAbsen menampilkan seluruh riwayat absen pribadi user yang sedang login (GET /absen/saya)
func GetMyAbsen(c *gin.Context) {
	userIDVal, exists := c.Get("user_id") // Ambil user_id dari AuthMiddleware
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"pesan": "User belum login"})
		return
	}
	userID := userIDVal.(uint) // Konversi ke uint

	var daftarAbsen []models.Absen
	if err := config.DB.Where("user_id = ?", userID).Order("tanggal desc, id desc").Find(&daftarAbsen).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"pesan": "Gagal mengambil riwayat absen"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"total": len(daftarAbsen),
		"data":  daftarAbsen,
	})
}