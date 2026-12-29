package handlers

import (
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"absen-api/config"
	"absen-api/models"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func UploadFotoSelfie(c *gin.Context) {
	id := c.Param("id")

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

	// 2. Pastikan file dikirim lewat form-data dengan key "foto"
	file, err := c.FormFile("foto")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"pesan": "File foto wajib diunggah dengan key 'foto'"})
		return
	}

	// 3. Validasi ukuran maksimal 5 MB
	const maxSize = 5 << 20 // 5 MB
	if file.Size > maxSize {
		c.JSON(http.StatusBadRequest, gin.H{"pesan": "Ukuran foto maksimal 5 MB"})
		return
	}

	// 4. Validasi ekstensi file (hanya gambar)
	ext := strings.ToLower(filepath.Ext(file.Filename))
	allowedExt := map[string]bool{
		".jpg":  true,
		".jpeg": true,
		".png":  true,
		".webp": true,
	}
	if !allowedExt[ext] {
		c.JSON(http.StatusBadRequest, gin.H{"pesan": "Format file tidak didukung. Gunakan JPG, JPEG, PNG, atau WEBP"})
		return
	}

	// 5. Pastikan folder uploads/ tersedia
	uploadDir := "uploads"
	if err := os.MkdirAll(uploadDir, os.ModePerm); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"pesan": "Gagal membuat folder uploads"})
		return
	}

	// 6. Buat nama file unik supaya tidak saling menimpa
	namaFile := fmt.Sprintf("selfie_absen_%d_%d%s", absen.ID, time.Now().Unix(), ext)
	pathSimpan := filepath.Join(uploadDir, namaFile)

	// 7. Simpan file ke folder uploads/
	if err := c.SaveUploadedFile(file, pathSimpan); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"pesan": "Gagal menyimpan foto selfie"})
		return
	}

	// 8. Simpan path file ke database
	absen.FotoBukti = pathSimpan
	if err := config.DB.Omit("CreatedAt").Save(&absen).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"pesan": "Gagal menyimpan data foto ke database"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"pesan": "Foto selfie berhasil diunggah",
		"data":  absen,
	})
}