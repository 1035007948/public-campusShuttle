package schemas

import "time"

type BatchCreateDTO struct {
	BatchCode   string    `json:"batch_code" binding:"required"`
	BatchName   string    `json:"batch_name"`
	BatchType   string    `json:"batch_type"`
	Status      string    `json:"status"`
	StartDate   time.Time `json:"start_date"`
	EndDate     time.Time `json:"end_date"`
	Responsible string    `json:"responsible"`
	Remarks     string    `json:"remarks"`
}

type BatchUpdateDTO struct {
	BatchName   string    `json:"batch_name"`
	BatchType   string    `json:"batch_type"`
	Status      string    `json:"status"`
	StartDate   time.Time `json:"start_date"`
	EndDate     time.Time `json:"end_date"`
	Responsible string    `json:"responsible"`
	Remarks     string    `json:"remarks"`
}

type BatchResponse struct {
	ID          uint      `json:"id"`
	BatchCode   string    `json:"batch_code"`
	BatchName   string    `json:"batch_name"`
	BatchType   string    `json:"batch_type"`
	Status      string    `json:"status"`
	StartDate   time.Time `json:"start_date"`
	EndDate     time.Time `json:"end_date"`
	Responsible string    `json:"responsible"`
	Remarks     string    `json:"remarks"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type VehicleCreateDTO struct {
	VehicleCode  string    `json:"vehicle_code" binding:"required"`
	VehicleType  string    `json:"vehicle_type" binding:"required"`
	PlateNumber  string    `json:"plate_number"`
	Capacity     int       `json:"capacity" binding:"required"`
	Status       string    `json:"status"`
	PurchaseDate time.Time `json:"purchase_date"`
	DriverName   string    `json:"driver_name"`
	DriverPhone  string    `json:"driver_phone"`
	Remarks      string    `json:"remarks"`
}

type VehicleUpdateDTO struct {
	VehicleType  string    `json:"vehicle_type"`
	PlateNumber  string    `json:"plate_number"`
	Capacity     int       `json:"capacity"`
	Status       string    `json:"status"`
	PurchaseDate time.Time `json:"purchase_date"`
	DriverName   string    `json:"driver_name"`
	DriverPhone  string    `json:"driver_phone"`
	Remarks      string    `json:"remarks"`
}

type VehicleResponse struct {
	ID           uint      `json:"id"`
	VehicleCode  string    `json:"vehicle_code"`
	VehicleType  string    `json:"vehicle_type"`
	PlateNumber  string    `json:"plate_number"`
	Capacity     int       `json:"capacity"`
	Status       string    `json:"status"`
	PurchaseDate time.Time `json:"purchase_date"`
	DriverName   string    `json:"driver_name"`
	DriverPhone  string    `json:"driver_phone"`
	Remarks      string    `json:"remarks"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

type DriverCreateDTO struct {
	DriverCode string    `json:"driver_code" binding:"required"`
	Name       string    `json:"name" binding:"required"`
	Phone      string    `json:"phone"`
	LicenseNo  string    `json:"license_no"`
	Status     string    `json:"status"`
	HireDate   time.Time `json:"hire_date"`
	Remarks    string    `json:"remarks"`
}

type DriverUpdateDTO struct {
	Name       string    `json:"name"`
	Phone      string    `json:"phone"`
	LicenseNo  string    `json:"license_no"`
	Status     string    `json:"status"`
	HireDate   time.Time `json:"hire_date"`
	Remarks    string    `json:"remarks"`
}

type DriverResponse struct {
	ID          uint      `json:"id"`
	DriverCode  string    `json:"driver_code"`
	Name        string    `json:"name"`
	Phone       string    `json:"phone"`
	LicenseNo   string    `json:"license_no"`
	Status      string    `json:"status"`
	HireDate    time.Time `json:"hire_date"`
	Remarks     string    `json:"remarks"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type MaintenanceRecordCreateDTO struct {
	VehicleID       uint    `json:"vehicle_id" binding:"required"`
	MaintenanceType string `json:"maintenance_type" binding:"required"`
	MaintenanceDate time.Time `json:"maintenance_date"`
	Description    string `json:"description" binding:"required"`
	Cost           float64 `json:"cost"`
	Technician     string `json:"technician"`
	NextDate       time.Time `json:"next_date"`
	Remarks        string `json:"remarks"`
}

type MaintenanceRecordUpdateDTO struct {
	MaintenanceType string    `json:"maintenance_type"`
	MaintenanceDate time.Time `json:"maintenance_date"`
	Description    string    `json:"description"`
	Cost           float64   `json:"cost"`
	Technician     string    `json:"technician"`
	NextDate       time.Time `json:"next_date"`
	Remarks        string    `json:"remarks"`
}

type MaintenanceRecordResponse struct {
	ID              uint      `json:"id"`
	VehicleID       uint      `json:"vehicle_id"`
	MaintenanceType string    `json:"maintenance_type"`
	MaintenanceDate time.Time `json:"maintenance_date"`
	Description     string    `json:"description"`
	Cost            float64   `json:"cost"`
	Technician      string    `json:"technician"`
	NextDate        time.Time `json:"next_date"`
	Remarks         string    `json:"remarks"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

type RouteStationCreateDTO struct {
	RouteID   uint `json:"route_id" binding:"required"`
	StationID uint `json:"station_id" binding:"required"`
	Sequence  int  `json:"sequence" binding:"required"`
	Distance  int  `json:"distance"`
	Duration  int  `json:"duration"`
}

type RouteStationUpdateDTO struct {
	Sequence  int `json:"sequence"`
	Distance  int `json:"distance"`
	Duration  int `json:"duration"`
}

type RouteStationResponse struct {
	ID        uint      `json:"id"`
	RouteID   uint      `json:"route_id"`
	StationID uint      `json:"station_id"`
	Sequence  int       `json:"sequence"`
	Distance  int       `json:"distance"`
	Duration  int       `json:"duration"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
