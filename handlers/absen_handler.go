package handlers

import (
	"net/http"

	"absen-api/config"
	"absen-api/models"

	"github.com/gin-gonic/gin"
)

// 1. Lihat semua absen ATAU cari berdasarkan nama
func GetAbsen(c *gin.Context) {
	daftarAbsen := []models.Absen{}
	nama := c.Query("nama")

	var err error
	if nama != "" {
		err = config.DB.Where("nama LIKE ?", "%"+nama+"%").Find(&daftarAbsen).Error
	} else {
		err = config.DB.Find(&daftarAbsen).Error
	}

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"pesan": "Gagal mengambil data"})
		return
	}
	c.JSON(http.StatusOK, daftarAbsen)
}

// 2. Tambah absen baru
func CreateAbsen(c *gin.Context) {
	var absenBaru models.Absen

	if err := c.ShouldBindJSON(&absenBaru); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"pesan": "Format data tidak valid"})
		return
	}

	if absenBaru.Nama == "" {
		c.JSON(http.StatusBadRequest, gin.H{"pesan": "Nama wajib diisi"})
		return
	}

	if absenBaru.Status == "" {
		absenBaru.Status = "Hadir"
	}

	if err := config.DB.Create(&absenBaru).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"pesan": "Gagal menyimpan absen"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"pesan": "Absen berhasil disimpan ke MySQL",
		"data":  absenBaru,
	})
}

// 3. Ubah nama atau status absen berdasarkan ID
func UpdateAbsen(c *gin.Context) {
	id := c.Param("id")

	var absen models.Absen
	if err := config.DB.First(&absen, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"pesan": "Data absen tidak ditemukan"})
		return
	}

	var input models.Absen
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"pesan": "Format data tidak valid"})
		return
	}

	if input.Nama != "" {
		absen.Nama = input.Nama
	}
	if input.Status != "" {
		absen.Status = input.Status
	}

	if err := config.DB.Omit("CreatedAt").Save(&absen).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"pesan": "Gagal mengubah data"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"pesan": "Data absen berhasil diubah",
		"data":  absen,
	})
}

// 4. Hapus data absen berdasarkan ID
func DeleteAbsen(c *gin.Context) {
	id := c.Param("id")

	var absen models.Absen
	if err := config.DB.First(&absen, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"pesan": "Data absen tidak ditemukan"})
		return
	}

	if err := config.DB.Delete(&absen).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"pesan": "Gagal menghapus data"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"pesan": "Data absen berhasil dihapus",
	})
}