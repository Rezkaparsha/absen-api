package models // Menandakan file ini berada di package "models" (cetakan tabel database)

import "time" // Paket bawaan Go untuk tipe data tanggal dan jam (time.Time)

// Struct Absen mewakili 1 baris data di tabel "absen" pada MySQL
type Absen struct {
	ID          uint       `json:"id" gorm:"primaryKey"`                          // ID unik angka positif, otomatis terisi & naik (Auto Increment)
	UserID      *uint      `json:"user_id" gorm:"index"`                          // ID pemilik absen (relasi ke tabel users); pointer (*) artinya boleh bernilai NULL
	Nama        string     `json:"nama" gorm:"size:100;not null"`                 // Nama lengkap pemilik absen, maks 100 karakter, wajib diisi
	Tanggal     string     `json:"tanggal" gorm:"size:10;index"`                  // Tanggal absen format "YYYY-MM-DD" (diindeks supaya pencarian lebih cepat)
	Status      string     `json:"status" gorm:"size:20;default:'Hadir'"`         // Status kehadiran: Hadir, Terlambat, Izin, atau Sakit
	ClockIn     *time.Time `json:"clock_in"`                                      // Jam masuk; pointer (*) supaya boleh NULL (misal saat Izin/Sakit)
	ClockOut    *time.Time `json:"clock_out"`                                     // Jam pulang; pointer (*) supaya boleh NULL sebelum clock-out
	DurasiMenit int        `json:"durasi_menit" gorm:"default:0"`                 // Total durasi kerja dalam satuan menit (dipakai untuk rekap angka)
	DurasiTeks  string     `json:"durasi_teks" gorm:"size:50"`                    // Teks durasi yang mudah dibaca, contoh: "1 jam 37 menit"
	Terlambat   bool       `json:"terlambat" gorm:"default:false"`                // Penanda true/false apakah clock-in lewat dari jam 08:00
	Alasan      string     `json:"alasan" gorm:"type:text"`                       // Alasan terlambat, izin, atau sakit
	LokasiKerja string     `json:"lokasi_kerja" gorm:"size:100"`                  // BARU (opsional): lokasi kerja user, misal "WFO Kantor" atau "WFH"
	Catatan     string     `json:"catatan" gorm:"type:text"`                      // BARU (opsional): catatan aktivitas harian atau keterangan tambahan
	FotoBukti   string     `json:"foto_bukti" gorm:"size:255"`                    // Path/alamat file foto selfie di server, contoh: "uploads/selfie_..."
	CreatedAt   time.Time  `json:"created_at"`                                    // Waktu baris data dibuat (diisi otomatis oleh GORM)
	UpdatedAt   time.Time  `json:"updated_at"`                                    // Waktu baris data terakhir diubah (diperbarui otomatis oleh GORM)
}

func (Absen) TableName() string {
	return "absen"
}