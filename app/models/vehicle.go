package models

import (
	"strings"
	"time"

	"gorm.io/gorm"
)

type Vehicle struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	Name        string    `gorm:"size:100;not null" json:"name"`
	Type        string    `gorm:"size:50;not null" json:"type"`
	PlateNumber string    `gorm:"size:15;uniqueIndex;not null" json:"plate_number"`
	DailyRate   int64     `gorm:"not null" json:"daily_rate"`
	Status      string    `gorm:"size:20;default:available" json:"status"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// Membersihkan data kendaraan sebelum disimpan.
func (v *Vehicle) BeforeSave(tx *gorm.DB) error {
	v.Name = strings.TrimSpace(v.Name)
	v.Type = strings.TrimSpace(v.Type)
	v.PlateNumber = strings.ToUpper(strings.TrimSpace(v.PlateNumber))
	v.Status = strings.ToLower(strings.TrimSpace(v.Status))

	if v.Status == "" {
		v.Status = "available"
	}

	return nil
}
