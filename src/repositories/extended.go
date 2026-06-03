package repositories

import (
	"shuttle-bus-management/src/models"
	"gorm.io/gorm"
)

type BatchRepository struct {
	db *gorm.DB
}

func NewBatchRepository(db *gorm.DB) *BatchRepository {
	return &BatchRepository{db: db}
}

func (r *BatchRepository) Create(batch *models.Batch) error {
	return r.db.Create(batch).Error
}

func (r *BatchRepository) GetByID(id uint) (*models.Batch, error) {
	var batch models.Batch
	err := r.db.First(&batch, id).Error
	if err != nil {
		return nil, err
	}
	return &batch, nil
}

func (r *BatchRepository) GetByCode(code string) (*models.Batch, error) {
	var batch models.Batch
	err := r.db.Where("batch_code = ?", code).First(&batch).Error
	if err != nil {
		return nil, err
	}
	return &batch, nil
}

func (r *BatchRepository) List(page, pageSize int) ([]models.Batch, int64, error) {
	var batches []models.Batch
	var total int64
	
	r.db.Model(&models.Batch{}).Count(&total)
	
	offset := (page - 1) * pageSize
	err := r.db.Offset(offset).Limit(pageSize).Find(&batches).Error
	
	return batches, total, err
}

func (r *BatchRepository) Update(batch *models.Batch) error {
	return r.db.Save(batch).Error
}

func (r *BatchRepository) Delete(id uint) error {
	return r.db.Delete(&models.Batch{}, id).Error
}

type VehicleRepository struct {
	db *gorm.DB
}

func NewVehicleRepository(db *gorm.DB) *VehicleRepository {
	return &VehicleRepository{db: db}
}

func (r *VehicleRepository) Create(vehicle *models.Vehicle) error {
	return r.db.Create(vehicle).Error
}

func (r *VehicleRepository) GetByID(id uint) (*models.Vehicle, error) {
	var vehicle models.Vehicle
	err := r.db.First(&vehicle, id).Error
	if err != nil {
		return nil, err
	}
	return &vehicle, nil
}

func (r *VehicleRepository) GetByCode(code string) (*models.Vehicle, error) {
	var vehicle models.Vehicle
	err := r.db.Where("vehicle_code = ?", code).First(&vehicle).Error
	if err != nil {
		return nil, err
	}
	return &vehicle, nil
}

func (r *VehicleRepository) List(page, pageSize int) ([]models.Vehicle, int64, error) {
	var vehicles []models.Vehicle
	var total int64
	
	r.db.Model(&models.Vehicle{}).Count(&total)
	
	offset := (page - 1) * pageSize
	err := r.db.Offset(offset).Limit(pageSize).Find(&vehicles).Error
	
	return vehicles, total, err
}

func (r *VehicleRepository) Update(vehicle *models.Vehicle) error {
	return r.db.Save(vehicle).Error
}

func (r *VehicleRepository) Delete(id uint) error {
	return r.db.Delete(&models.Vehicle{}, id).Error
}

func (r *VehicleRepository) GetAvailable() ([]models.Vehicle, error) {
	var vehicles []models.Vehicle
	err := r.db.Where("status = ?", "available").Find(&vehicles).Error
	return vehicles, err
}

type DriverRepository struct {
	db *gorm.DB
}

func NewDriverRepository(db *gorm.DB) *DriverRepository {
	return &DriverRepository{db: db}
}

func (r *DriverRepository) Create(driver *models.Driver) error {
	return r.db.Create(driver).Error
}

func (r *DriverRepository) GetByID(id uint) (*models.Driver, error) {
	var driver models.Driver
	err := r.db.First(&driver, id).Error
	if err != nil {
		return nil, err
	}
	return &driver, nil
}

func (r *DriverRepository) GetByCode(code string) (*models.Driver, error) {
	var driver models.Driver
	err := r.db.Where("driver_code = ?", code).First(&driver).Error
	if err != nil {
		return nil, err
	}
	return &driver, nil
}

func (r *DriverRepository) List(page, pageSize int) ([]models.Driver, int64, error) {
	var drivers []models.Driver
	var total int64
	
	r.db.Model(&models.Driver{}).Count(&total)
	
	offset := (page - 1) * pageSize
	err := r.db.Offset(offset).Limit(pageSize).Find(&drivers).Error
	
	return drivers, total, err
}

func (r *DriverRepository) Update(driver *models.Driver) error {
	return r.db.Save(driver).Error
}

func (r *DriverRepository) Delete(id uint) error {
	return r.db.Delete(&models.Driver{}, id).Error
}

type MaintenanceRecordRepository struct {
	db *gorm.DB
}

func NewMaintenanceRecordRepository(db *gorm.DB) *MaintenanceRecordRepository {
	return &MaintenanceRecordRepository{db: db}
}

func (r *MaintenanceRecordRepository) Create(record *models.MaintenanceRecord) error {
	return r.db.Create(record).Error
}

func (r *MaintenanceRecordRepository) GetByID(id uint) (*models.MaintenanceRecord, error) {
	var record models.MaintenanceRecord
	err := r.db.First(&record, id).Error
	if err != nil {
		return nil, err
	}
	return &record, nil
}

func (r *MaintenanceRecordRepository) List(page, pageSize int) ([]models.MaintenanceRecord, int64, error) {
	var records []models.MaintenanceRecord
	var total int64
	
	r.db.Model(&models.MaintenanceRecord{}).Count(&total)
	
	offset := (page - 1) * pageSize
	err := r.db.Offset(offset).Limit(pageSize).Find(&records).Error
	
	return records, total, err
}

func (r *MaintenanceRecordRepository) Update(record *models.MaintenanceRecord) error {
	return r.db.Save(record).Error
}

func (r *MaintenanceRecordRepository) Delete(id uint) error {
	return r.db.Delete(&models.MaintenanceRecord{}, id).Error
}

type RouteStationRepository struct {
	db *gorm.DB
}

func NewRouteStationRepository(db *gorm.DB) *RouteStationRepository {
	return &RouteStationRepository{db: db}
}

func (r *RouteStationRepository) Create(rs *models.RouteStation) error {
	return r.db.Create(rs).Error
}

func (r *RouteStationRepository) GetByID(id uint) (*models.RouteStation, error) {
	var rs models.RouteStation
	err := r.db.First(&rs, id).Error
	if err != nil {
		return nil, err
	}
	return &rs, nil
}

func (r *RouteStationRepository) ListByRouteID(routeID uint) ([]models.RouteStation, error) {
	var rs []models.RouteStation
	err := r.db.Where("route_id = ?", routeID).Order("sequence ASC").Find(&rs).Error
	return rs, err
}

func (r *RouteStationRepository) Update(rs *models.RouteStation) error {
	return r.db.Save(rs).Error
}

func (r *RouteStationRepository) Delete(id uint) error {
	return r.db.Delete(&models.RouteStation{}, id).Error
}
