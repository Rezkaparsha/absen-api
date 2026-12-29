package models

import "time"

type Holiday struct {
	ID         uint      `json:"id" gorm:"primaryKey"`
	Tanggal    string    `json:"tanggal" gorm:"size:10;uniqueIndex;not null"`
	Keterangan string    `json:"keterangan" gorm:"size:150;not null"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

func (Holiday) TableName() string {
	return "holidays"
}