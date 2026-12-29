package handlers

import (
	"errors"
	"net/http"
	"os"
	"strings"
	"time"

	"absen-api/config"
	"absen-api/models"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

// Wadah input khusus register (supaya password tetap terbaca meski model pakai json:"-")
type RegisterInput struct {
	Nama     string `json:"nama"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

type LoginInput struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

// 1. Daftar akun baru
func Register(c *gin.Context) {
	var input RegisterInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"pesan": "Format data tidak valid"})
		return
	}

	input.Nama = strings.TrimSpace(input.Nama)
	input.Email = strings.ToLower(strings.TrimSpace(input.Email))

	if input.Nama == "" || input.Email == "" || input.Password == "" {
		c.JSON(http.StatusBadRequest, gin.H{"pesan": "Nama, email, dan password wajib diisi"})
		return
	}

	if len(input.Password) < 6 {
		c.JSON(http.StatusBadRequest, gin.H{"pesan": "Password minimal 6 karakter"})
		return
	}

	// Cek apakah email sudah dipakai
	var existing models.User
	err := config.DB.Where("email = ?", input.Email).First(&existing).Error
	if err == nil {
		c.JSON(http.StatusConflict, gin.H{"pesan": "Email sudah terdaftar"})
		return
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		c.JSON(http.StatusInternalServerError, gin.H{"pesan": "Gagal memeriksa email"})
		return
	}

	// Acak password sebelum disimpan ke MySQL
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(input.Password), bcrypt.DefaultCost)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"pesan": "Gagal memproses password"})
		return
	}

	user := models.User{
		Nama:     input.Nama,
		Email:    input.Email,
		Password: string(hashedPassword),
	}

	if err := config.DB.Create(&user).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"pesan": "Gagal mendaftarkan akun"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"pesan": "Registrasi berhasil",
		"data":  user,
	})
}

// 2. Login dan dapatkan token JWT
func Login(c *gin.Context) {
	var input LoginInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"pesan": "Format data tidak valid"})
		return
	}

	input.Email = strings.ToLower(strings.TrimSpace(input.Email))
	if input.Email == "" || input.Password == "" {
		c.JSON(http.StatusBadRequest, gin.H{"pesan": "Email dan password wajib diisi"})
		return
	}

	// Cari akun berdasarkan email
	var user models.User
	if err := config.DB.Where("email = ?", input.Email).First(&user).Error; err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"pesan": "Email atau password salah"})
		return
	}

	// Cocokkan password asli dengan password acak di database
	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(input.Password)); err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"pesan": "Email atau password salah"})
		return
	}

	// Ambil kunci rahasia JWT dari .env
	secret := os.Getenv("JWT_SECRET")
	if secret == "" {
		c.JSON(http.StatusInternalServerError, gin.H{"pesan": "JWT_SECRET belum diatur di file .env"})
		return
	}

	// Buat kartu identitas JWT (berlaku 24 jam)
	claims := jwt.MapClaims{
		"user_id": user.ID,
		"email":   user.Email,
		"exp":     time.Now().Add(24 * time.Hour).Unix(),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString([]byte(secret))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"pesan": "Gagal membuat token"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"pesan": "Login berhasil",
		"token": tokenString,
		"user":  user,
	})
}