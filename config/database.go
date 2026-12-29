package config

import (
	"fmt"
	"log"
	"os"

	"absen-api/models"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

var DB *gorm.DB

func ConnectDatabase() {
	dbUser := os.Getenv("DB_USER")
	dbPass := os.Getenv("DB_PASS")
	dbHost := os.Getenv("DB_HOST")
	dbPort := os.Getenv("DB_PORT")
	dbName := os.Getenv("DB_NAME")

	if dbHost == "" || dbName == "" {
		log.Fatal("Konfigurasi DB di file .env belum lengkap. Pastikan file .env sudah dibuat sejajar dengan main.go")
	}

	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		dbUser, dbPass, dbHost, dbPort, dbName,
	)

	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("Gagal konek ke MySQL Laragon: ", err)
	}

	if err := db.AutoMigrate(&models.Absen{}, &models.User{}, &models.Holiday{}); err != nil {
		log.Fatal("Gagal membuat tabel: ", err)
	}

	DB = db
}