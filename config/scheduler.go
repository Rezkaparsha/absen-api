package config

import (
	"fmt"
	"log"
	"time"

	"absen-api/models"
)

// StartAutoClockOut menjalankan pengecekan otomatis setiap 1 menit di latar belakang
func StartAutoClockOut() {
	go func() {
		ticker := time.NewTicker(1 * time.Minute)
		defer ticker.Stop()

		// Jalankan sekali saat server baru menyala (jaga-jaga server dinyalakan lewat jam 17:00)
		prosesAutoClockOut()

		for range ticker.C {
			prosesAutoClockOut()
		}
	}()
}

func prosesAutoClockOut() {
	now := time.Now()
	batasPulang := time.Date(now.Year(), now.Month(), now.Day(), 17, 0, 0, 0, now.Location())

	// Kalau belum jam 17:00, tidak melakukan apa-apa
	if now.Before(batasPulang) {
		return
	}

	tanggalHariIni := now.Format("2006-01-02")

	// Cari semua absen hari ini yang sudah clock-in tapi belum clock-out
	var daftarAbsen []models.Absen
	err := DB.Where("tanggal = ? AND clock_in IS NOT NULL AND clock_out IS NULL", tanggalHariIni).Find(&daftarAbsen).Error
	if err != nil {
		log.Println("Auto clock-out gagal mengambil data:", err)
		return
	}

	for _, absen := range daftarAbsen {
		durasiMenit := int(batasPulang.Sub(*absen.ClockIn).Minutes())
		if durasiMenit < 0 {
			durasiMenit = 0
		}
		jam := durasiMenit / 60
		menit := durasiMenit % 60

		absen.ClockOut = &batasPulang
		absen.DurasiMenit = durasiMenit
		absen.DurasiTeks = fmt.Sprintf("%d jam %d menit", jam, menit)

		if err := DB.Omit("CreatedAt").Save(&absen).Error; err != nil {
			log.Printf("Auto clock-out gagal untuk %s (ID %d): %v\n", absen.Nama, absen.ID, err)
			continue
		}

		log.Printf("Auto clock-out berhasil: %s (ID %d) — %s\n", absen.Nama, absen.ID, absen.DurasiTeks)
	}
}