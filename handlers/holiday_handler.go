package handlers

import (
	"errors"
	"net/http"
	"strings"
	"time"

	"absen-api/config"
	"absen-api/models"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type HolidayInput struct {
	Tanggal    string `json:"tanggal"`    // Format: YYYY-MM-DD
	Keterangan string `json:"keterangan"`
}

// 1. Lihat semua hari libur
func GetHolidays(c *gin.Context) {
	holidays := []models.Holiday{}
	if err := config.DB.Order("tanggal asc").Find(&holidays).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"pesan": "Gagal mengambil data hari libur"})
		return
	}
	c.JSON(http.StatusOK, holidays)
}

// 2. Tambah tanggal merah / hari libur baru
func CreateHoliday(c *gin.Context) {
	var input HolidayInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"pesan": "Format data tidak valid"})
		return
	}

	input.Tanggal = strings.TrimSpace(input.Tanggal)
	input.Keterangan = strings.TrimSpace(input.Keterangan)

	if input.Tanggal == "" || input.Keterangan == "" {
		c.JSON(http.StatusBadRequest, gin.H{"pesan": "Tanggal dan keterangan wajib diisi"})
		return
	}

	// Validasi format tanggal YYYY-MM-DD
	if _, err := time.Parse("2006-01-02", input.Tanggal); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"pesan": "Format tanggal harus YYYY-MM-DD (contoh: 2027-01-01)"})
		return
	}

	holiday := models.Holiday{
		Tanggal:    input.Tanggal,
		Keterangan: input.Keterangan,
	}

	if err := config.DB.Create(&holiday).Error; err != nil {
		c.JSON(http.StatusConflict, gin.H{"pesan": "Tanggal libur tersebut sudah terdaftar"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"pesan": "Hari libur berhasil ditambahkan",
		"data":  holiday,
	})
}

// 3. Hapus hari libur
func DeleteHoliday(c *gin.Context) {
	id := c.Param("id")

	var holiday models.Holiday
	if err := config.DB.First(&holiday, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"pesan": "Data hari libur tidak ditemukan"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"pesan": "Gagal memeriksa data hari libur"})
		return
	}

	if err := config.DB.Delete(&holiday).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"pesan": "Gagal menghapus hari libur"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"pesan": "Hari libur berhasil dihapus"})
}

// Helper: cek apakah tanggal tersebut Sabtu, Minggu, atau terdaftar di tabel holidays
func isHariLibur(t time.Time) (bool, string) {
	if t.Weekday() == time.Saturday {
		return true, "Akhir pekan (Sabtu)"
	}
	if t.Weekday() == time.Sunday {
		return true, "Akhir pekan (Minggu)"
	}

	tglStr := t.Format("2006-01-02")
	var holiday models.Holiday
	if err := config.DB.Where("tanggal = ?", tglStr).First(&holiday).Error; err == nil {
		return true, holiday.Keterangan
	}

	return false, ""
}

// 4. Cek status harian user: apakah hari ini libur? atau ada hari kerja kemarin yang bolong?
func CekStatusHarian(c *gin.Context) {
	userIDVal, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"pesan": "User belum login"})
		return
	}
	userID := userIDVal.(uint)

	now := time.Now()
	hariIniStr := now.Format("2006-01-02")

	// Cek apakah hari ini libur
	if libur, ket := isHariLibur(now); libur {
		c.JSON(http.StatusOK, gin.H{
			"tanggal":      hariIniStr,
			"is_libur":     true,
			"keterangan":   ket,
			"hari_bolong":  []string{},
			"perlu_alasan": false,
			"pesan":        "Hari ini libur (" + ket + "), tidak perlu absen.",
		})
		return
	}

	// Cek mundur 7 hari ke belakang untuk mencari hari kerja tanpa kabar
	hariBolong := []string{}
	for i := 1; i <= 7; i++ {
		cekTgl := now.AddDate(0, 0, -i)
		if libur, _ := isHariLibur(cekTgl); libur {
			continue // Lewati Sabtu, Minggu, dan tanggal merah
		}

		tglStr := cekTgl.Format("2006-01-02")
		var absen models.Absen
		err := config.DB.Where("user_id = ? AND tanggal = ?", userID, tglStr).First(&absen).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			hariBolong = append(hariBolong, tglStr)
		}
	}

	perluAlasan := len(hariBolong) > 0
	pesan := "Aman, tidak ada hari kerja yang bolong."
	if perluAlasan {
		pesan = "Ada hari kerja sebelumnya tanpa kabar. Harap isi alasan tidak masuk terlebih dahulu."
	}

	c.JSON(http.StatusOK, gin.H{
		"tanggal":      hariIniStr,
		"is_libur":     false,
		"hari_bolong":  hariBolong,
		"perlu_alasan": perluAlasan,
		"pesan":        pesan,
	})
}