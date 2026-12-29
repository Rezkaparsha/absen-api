package main

import (
	"log"
	"os"

	"absen-api/config"
	"absen-api/handlers"
	"absen-api/middlewares"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	// 1. Baca isi file .env
	if err := godotenv.Load(); err != nil {
		log.Println("Info: file .env tidak ditemukan, memakai environment sistem")
	}

	// 2. Sambungkan ke MySQL Laragon & jalankan AutoMigrate
	config.ConnectDatabase()

	// BARU: Aktifkan penjadwal auto clock-out jam 17:00
	config.StartAutoClockOut()

	// 3. Siapkan resepsionis (Gin)
	r := gin.Default()

	// 4. Pintu publik (boleh diakses tanpa login)
	r.POST("/register", handlers.Register)
	r.POST("/login", handlers.Login)

	// 5. Pintu dijaga satpam (wajib bawa token JWT)
	absen := r.Group("/absen")
	absen.Use(middlewares.AuthMiddleware())
	{
		absen.GET("", handlers.GetAbsen)
		absen.GET("/saya", handlers.GetMyAbsen)
		absen.GET("/status-harian", handlers.CekStatusHarian)
		absen.POST("/clock-in", handlers.ClockIn)
		absen.POST("/clock-out", handlers.ClockOut)
		absen.POST("", handlers.CreateAbsen)
		absen.PUT("/:id", handlers.UpdateAbsen)
		absen.DELETE("/:id", handlers.DeleteAbsen)
		absen.POST("/:id/foto", handlers.UploadFotoSelfie)
		absen.POST("/izin", handlers.CreateIzin)
	absen.GET("/rekap", handlers.GetRekapBulanan)
	}

	// Tambahkan grup baru untuk holidays (juga dijaga JWT)
	holidays := r.Group("/holidays")
	holidays.Use(middlewares.AuthMiddleware())
	{
		holidays.GET("", handlers.GetHolidays)
		holidays.POST("", handlers.CreateHoliday)
		holidays.DELETE("/:id", handlers.DeleteHoliday)
	}

	r.Static("/uploads", "./uploads")
	r.Static("/assets", "./web/assets")
	r.StaticFile("/", "./web/index.html")

	// 6. Ambil port dari .env (kalau kosong, pakai 8080)
	port := os.Getenv("APP_PORT")
	if port == "" {
		port = "8080"
	}

	// 7. Jalankan server
	r.Run(":" + port)
}