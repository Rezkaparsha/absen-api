package models

import "time"

type Absen struct {
	ID          uint       `json:"id" gorm:"primaryKey"`
	UserID      *uint      `json:"user_id" gorm:"index"`
	Nama        string     `json:"nama" gorm:"size:100;not null"`
	Tanggal     string     `json:"tanggal" gorm:"size:10;index"`
	Status      string     `json:"status" gorm:"size:20;default:'Hadir'"`
	ClockIn     *time.Time `json:"clock_in"`
	ClockOut    *time.Time `json:"clock_out"`
	DurasiMenit int        `json:"durasi_menit" gorm:"default:0"`
	DurasiTeks  string     `json:"durasi_teks" gorm:"size:50"`
	Terlambat   bool       `json:"terlambat" gorm:"default:false"`
	Alasan      string     `json:"alasan" gorm:"type:text"`
	FotoBukti   string     `json:"foto_bukti" gorm:"size:255"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}

func (Absen) TableName() string {
	return "absen"
}