package models

import (
	"time"
	"gorm.io/gorm"
)

type Batch struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	BatchCode   string    `gorm:"size:50;uniqueIndex;not null" json:"batch_code"`
	BatchName   string    `gorm:"size:100" json:"batch_name"`
	BatchType   string    `gorm:"size:50" json:"batch_type"`
	Status      string    `gorm:"size:20;default:'draft'" json:"status"`
	StartDate   time.Time `json:"start_date"`
	EndDate     time.Time `json:"end_date"`
	Responsible string    `gorm:"size:50" json:"responsible"`
	Remarks     string    `gorm:"type:text" json:"remarks"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

func (Batch) TableName() string {
	return "batches"
}

type Vehicle struct {
	ID           uint      `gorm:"primaryKey" json:"id"`
	VehicleCode  string    `gorm:"size:50;uniqueIndex;not null" json:"vehicle_code"`
	VehicleType  string    `gorm:"size:50;not null" json:"vehicle_type"`
	PlateNumber  string    `gorm:"size:20;uniqueIndex" json:"plate_number"`
	Capacity     int       `gorm:"not null" json:"capacity"`
	Status       string    `gorm:"size:20;default:'available'" json:"status"`
	PurchaseDate time.Time `json:"purchase_date"`
	DriverName   string    `gorm:"size:50" json:"driver_name"`
	DriverPhone  string    `gorm:"size:20" json:"driver_phone"`
	Remarks      string    `gorm:"type:text" json:"remarks"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

func (Vehicle) TableName() string {
	return "vehicles"
}

type Driver struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	DriverCode  string    `gorm:"size:50;uniqueIndex;not null" json:"driver_code"`
	Name        string    `gorm:"size:50;not null" json:"name"`
	Phone       string    `gorm:"size:20" json:"phone"`
	LicenseNo   string    `gorm:"size:30" json:"license_no"`
	Status      string    `gorm:"size:20;default:'active'" json:"status"`
	HireDate    time.Time `json:"hire_date"`
	Remarks     string    `gorm:"type:text" json:"remarks"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

func (Driver) TableName() string {
	return "drivers"
}

type MaintenanceRecord struct {
	ID           uint      `gorm:"primaryKey" json:"id"`
	VehicleID    uint      `gorm:"index;not null" json:"vehicle_id"`
	MaintenanceType string `gorm:"size:50" json:"maintenance_type"`
	MaintenanceDate time.Time `json:"maintenance_date"`
	Description  string    `gorm:"type:text" json:"description"`
	Cost         float64   `json:"cost"`
	Technician   string    `gorm:"size:50" json:"technician"`
	NextDate     time.Time `json:"next_date"`
	Remarks      string    `gorm:"type:text" json:"remarks"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

func (MaintenanceRecord) TableName() string {
	return "maintenance_records"
}

type RouteStation struct {
	ID        uint `gorm:"primaryKey" json:"id"`
	RouteID   uint `gorm:"index;not null" json:"route_id"`
	StationID uint `gorm:"index;not null" json:"station_id"`
	Sequence  int  `gorm:"not null" json:"sequence"`
	Distance  int  `json:"distance"`
	Duration  int  `json:"duration"`
	
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (RouteStation) TableName() string {
	return "route_stations"
}
