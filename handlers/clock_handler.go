package handlers

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"absen-api/config"
	"absen-api/models"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type ClockInInput struct {
	Alasan string `json:"alasan"`
}

// 1. Absen Masuk (Clock-In)
func ClockIn(c *gin.Context) {
	// Ambil user_id yang dititipkan AuthMiddleware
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

	now := time.Now()
	tanggalHariIni := now.Format("2006-01-02")

	// Cegah clock-in dua kali di hari yang sama
	var existing models.Absen
	err := config.DB.Where("user_id = ? AND tanggal = ?", user.ID, tanggalHariIni).First(&existing).Error
	if err == nil {
		c.JSON(http.StatusConflict, gin.H{
			"pesan": "Kamu sudah absen hari ini",
			"data":  existing,
		})
		return
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		c.JSON(http.StatusInternalServerError, gin.H{"pesan": "Gagal memeriksa status absen"})
		return
	}

	// Baca JSON alasan (kalau body kosong saat tepat waktu, tetap dibolehkan)
	var input ClockInInput
	if c.Request.Body != nil && c.Request.ContentLength != 0 {
		if err := c.ShouldBindJSON(&input); err != nil && !errors.Is(err, io.EOF) {
			c.JSON(http.StatusBadRequest, gin.H{"pesan": "Format data tidak valid"})
			return
		}
	}
	input.Alasan = strings.TrimSpace(input.Alasan)

	// Aturan jam masuk maksimal 08:00:00
	batasMasuk := time.Date(now.Year(), now.Month(), now.Day(), 8, 0, 0, 0, now.Location())
	terlambat := now.After(batasMasuk)
	status := "Hadir"

	if terlambat {
		status = "Terlambat"
		if input.Alasan == "" {
			c.JSON(http.StatusBadRequest, gin.H{
				"pesan": "Kamu terlambat (lewat dari jam 08:00). Wajib mengisi alasan keterlambatan!",
			})
			return
		}
	}

	userIDCopy := user.ID
	clockInTime := now
	absen := models.Absen{
		UserID:    &userIDCopy,
		Nama:      user.Nama,
		Tanggal:   tanggalHariIni,
		Status:    status,
		ClockIn:   &clockInTime,
		Terlambat: terlambat,
		Alasan:    input.Alasan,
	}

	if err := config.DB.Create(&absen).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"pesan": "Gagal menyimpan clock-in"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"pesan": "Clock-in berhasil dicatat",
		"data":  absen,
	})
}

// 2. Absen Pulang (Clock-Out) & Hitung Durasi
func ClockOut(c *gin.Context) {
	userIDVal, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"pesan": "User belum login"})
		return
	}
	userID := userIDVal.(uint)

	now := time.Now()
	tanggalHariIni := now.Format("2006-01-02")

	var absen models.Absen
	err := config.DB.Where("user_id = ? AND tanggal = ?", userID, tanggalHariIni).First(&absen).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"pesan": "Kamu belum melakukan clock-in hari ini"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"pesan": "Gagal memeriksa data absen"})
		return
	}

	if absen.ClockIn == nil {
		c.JSON(http.StatusBadRequest, gin.H{"pesan": "Data hari ini bukan clock-in masuk kerja (tidak bisa clock-out)"})
		return
	}

	if absen.ClockOut != nil {
		c.JSON(http.StatusConflict, gin.H{
			"pesan": "Kamu sudah melakukan clock-out hari ini",
			"data":  absen,
		})
		return
	}

	// Hitung durasi dari jam clock-in asli sampai clock-out sekarang
	durasiMenit := int(now.Sub(*absen.ClockIn).Minutes())
	if durasiMenit < 0 {
		durasiMenit = 0
	}
	jam := durasiMenit / 60
	menit := durasiMenit % 60

	absen.ClockOut = &now
	absen.DurasiMenit = durasiMenit
	absen.DurasiTeks = fmt.Sprintf("%d jam %d menit", jam, menit)

	if err := config.DB.Omit("CreatedAt").Save(&absen).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"pesan": "Gagal menyimpan clock-out"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"pesan": "Clock-out berhasil dicatat",
		"data":  absen,
	})
}

// 3. Riwayat absen milik user yang sedang login
func GetMyAbsen(c *gin.Context) {
	userIDVal, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"pesan": "User belum login"})
		return
	}
	userID := userIDVal.(uint)

	daftarAbsen := []models.Absen{}
	if err := config.DB.Where("user_id = ?", userID).Order("id desc").Find(&daftarAbsen).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"pesan": "Gagal mengambil riwayat absen"})
		return
	}

	c.JSON(http.StatusOK, daftarAbsen)
}