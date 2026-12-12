package models

import (
	"strings"
	"time"

	"gorm.io/gorm"
)

type Customer struct {
	ID            uint      `gorm:"primaryKey" json:"id"`
	Name          string    `gorm:"size:100;not null" json:"name"`
	Email         string    `gorm:"size:100;uniqueIndex;not null" json:"email"`
	Phone         string    `gorm:"size:20;not null" json:"phone"`
	LicenseNumber string    `gorm:"size:30;uniqueIndex;not null" json:"license_number"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

// Membersihkan format data pelanggan sebelum disimpan.
func (c *Customer) BeforeSave(tx *gorm.DB) error {
	c.Name = strings.TrimSpace(c.Name)
	c.Email = strings.ToLower(strings.TrimSpace(c.Email))
	c.Phone = strings.TrimSpace(c.Phone)
	c.LicenseNumber = strings.ToUpper(strings.TrimSpace(c.LicenseNumber))

	return nil
}
