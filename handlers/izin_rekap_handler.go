package handlers

import (
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"absen-api/config"
	"absen-api/models"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type IzinInput struct {
	Tanggal string `json:"tanggal"` // Format: YYYY-MM-DD (kosong = hari ini)
	Status  string `json:"status"`  // "Izin" atau "Sakit"
	Alasan  string `json:"alasan"`
}

// 1. Isi Izin / Sakit (termasuk untuk menutup hari kerja yang bolong)
func CreateIzin(c *gin.Context) {
	userIDVal, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"pesan": "User belum login"})
		return
	}
	userID := userIDVal.(uint)

	var user models.User
	if err := config.DB.First(&user, userID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"pesan": "Akun user tidak ditemukan"})
		return
	}

	var input IzinInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"pesan": "Format data tidak valid"})
		return
	}

	input.Tanggal = strings.TrimSpace(input.Tanggal)
	if input.Tanggal == "" {
		input.Tanggal = time.Now().Format("2006-01-02")
	}

	// Validasi format tanggal YYYY-MM-DD
	if _, err := time.Parse("2006-01-02", input.Tanggal); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"pesan": "Format tanggal harus YYYY-MM-DD (contoh: 2026-12-28)"})
		return
	}

	input.Status = strings.TrimSpace(input.Status)
	input.Alasan = strings.TrimSpace(input.Alasan)

	if input.Status == "" {
		input.Status = "Izin"
	}
	if !strings.EqualFold(input.Status, "Izin") && !strings.EqualFold(input.Status, "Sakit") {
		c.JSON(http.StatusBadRequest, gin.H{"pesan": "Status hanya boleh 'Izin' atau 'Sakit'"})
		return
	}
	if input.Alasan == "" {
		c.JSON(http.StatusBadRequest, gin.H{"pesan": "Alasan wajib diisi"})
		return
	}

	// Cegah duplikat absen di tanggal yang sama
	var existing models.Absen
	err := config.DB.Where("user_id = ? AND tanggal = ?", user.ID, input.Tanggal).First(&existing).Error
	if err == nil {
		c.JSON(http.StatusConflict, gin.H{
			"pesan": "Sudah ada catatan absen/izin pada tanggal tersebut",
			"data":  existing,
		})
		return
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		c.JSON(http.StatusInternalServerError, gin.H{"pesan": "Gagal memeriksa data absen"})
		return
	}

	userIDCopy := user.ID
	absen := models.Absen{
		UserID:  &userIDCopy,
		Nama:    user.Nama,
		Tanggal: input.Tanggal,
		Status:  input.Status,
		Alasan:  input.Alasan,
	}

	if err := config.DB.Create(&absen).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"pesan": "Gagal menyimpan data izin/sakit"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"pesan": "Alasan tidak masuk berhasil dicatat",
		"data":  absen,
	})
}

// 2. Rekap absen bulanan milik user yang sedang login
func GetRekapBulanan(c *gin.Context) {
	userIDVal, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"pesan": "User belum login"})
		return
	}
	userID := userIDVal.(uint)

	bulan := strings.TrimSpace(c.Query("bulan"))
	if bulan == "" {
		bulan = time.Now().Format("2006-01") // Default: bulan ini
	}

	if _, err := time.Parse("2006-01", bulan); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"pesan": "Format bulan harus YYYY-MM (contoh: 2026-12)"})
		return
	}

	var daftarAbsen []models.Absen
	if err := config.DB.Where("user_id = ? AND tanggal LIKE ?", userID, bulan+"%").Order("tanggal asc").Find(&daftarAbsen).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"pesan": "Gagal mengambil rekap bulanan"})
		return
	}

	totalHadir := 0
	totalTerlambat := 0
	totalIzin := 0
	totalSakit := 0
	totalMenit := 0

	for _, a := range daftarAbsen {
		statusLower := strings.ToLower(a.Status)
		switch {
		case statusLower == "hadir":
			totalHadir++
		case statusLower == "terlambat" || a.Terlambat:
			totalTerlambat++
		case statusLower == "izin":
			totalIzin++
		case statusLower == "sakit":
			totalSakit++
		}
		totalMenit += a.DurasiMenit
	}

	jam := totalMenit / 60
	menit := totalMenit % 60

	c.JSON(http.StatusOK, gin.H{
		"bulan":            bulan,
		"total_data":       len(daftarAbsen),
		"total_hadir":      totalHadir,
		"total_terlambat":  totalTerlambat,
		"total_izin":       totalIzin,
		"total_sakit":      totalSakit,
		"total_menit":      totalMenit,
		"total_jam_kerja":  fmt.Sprintf("%d jam %d menit", jam, menit),
		"detail_kehadiran": daftarAbsen,
	})
}