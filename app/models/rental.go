package models

import "time"

type Rental struct {
	ID               uint       `gorm:"primaryKey" json:"id"`
	VehicleID        uint       `gorm:"not null;index" json:"vehicle_id"`
	CustomerID       uint       `gorm:"not null;index" json:"customer_id"`
	StartDate        time.Time  `gorm:"not null" json:"start_date"`
	EndDate          time.Time  `gorm:"not null" json:"end_date"`
	ActualReturnDate *time.Time `json:"actual_return_date"`
	TotalCost        int64      `gorm:"not null" json:"total_cost"`
	LateFee          int64      `gorm:"default:0" json:"late_fee"`
	Status           string     `gorm:"size:20;default:active" json:"status"`
	CreatedAt        time.Time  `json:"created_at"`
	UpdatedAt        time.Time  `json:"updated_at"`

	Vehicle  Vehicle  `gorm:"foreignKey:VehicleID" json:"vehicle,omitempty"`
	Customer Customer `gorm:"foreignKey:CustomerID" json:"customer,omitempty"`
}