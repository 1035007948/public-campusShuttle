package services

import (
	"shuttle-bus-management/src/models"
	"shuttle-bus-management/src/repositories"
	"shuttle-bus-management/src/schemas"
	"errors"
	"fmt"
	"time"
)

type BatchService struct {
	batchRepo *repositories.BatchRepository
	auditRepo *repositories.AuditLogRepository
}

func NewBatchService(batchRepo *repositories.BatchRepository, auditRepo *repositories.AuditLogRepository) *BatchService {
	return &BatchService{
		batchRepo: batchRepo,
		auditRepo:  auditRepo,
	}
}

func (s *BatchService) CreateBatch(dto schemas.BatchCreateDTO, operator string) (*models.Batch, error) {
	existing, _ := s.batchRepo.GetByCode(dto.BatchCode)
	if existing != nil {
		return nil, errors.New("batch code already exists")
	}
	
	batch := models.Batch{
		BatchCode:   dto.BatchCode,
		BatchName:   dto.BatchName,
		BatchType:   dto.BatchType,
		Status:      "draft",
		StartDate:   dto.StartDate,
		EndDate:     dto.EndDate,
		Responsible: dto.Responsible,
		Remarks:     dto.Remarks,
	}
	
	if err := s.batchRepo.Create(&batch); err != nil {
		return nil, err
	}
	
	s.auditRepo.Create(&models.AuditLog{
		EntityType: "batch",
		EntityID:   batch.ID,
		Action:     "create",
		Operator:   operator,
		NewValue:   fmt.Sprintf("Code: %s, Name: %s", batch.BatchCode, batch.BatchName),
	})
	
	return &batch, nil
}

func (s *BatchService) GetBatch(id uint) (*models.Batch, error) {
	return s.batchRepo.GetByID(id)
}

func (s *BatchService) ListBatches(page, pageSize int) ([]models.Batch, int64, error) {
	return s.batchRepo.List(page, pageSize)
}

func (s *BatchService) UpdateBatch(id uint, dto schemas.BatchUpdateDTO, operator string) (*models.Batch, error) {
	batch, err := s.batchRepo.GetByID(id)
	if err != nil {
		return nil, err
	}
	
	if dto.BatchName != "" {
		batch.BatchName = dto.BatchName
	}
	if dto.BatchType != "" {
		batch.BatchType = dto.BatchType
	}
	if dto.Status != "" {
		batch.Status = dto.Status
	}
	if !dto.StartDate.IsZero() {
		batch.StartDate = dto.StartDate
	}
	if !dto.EndDate.IsZero() {
		batch.EndDate = dto.EndDate
	}
	if dto.Responsible != "" {
		batch.Responsible = dto.Responsible
	}
	if dto.Remarks != "" {
		batch.Remarks = dto.Remarks
	}
	
	if err := s.batchRepo.Update(batch); err != nil {
		return nil, err
	}
	
	return batch, nil
}

func (s *BatchService) DeleteBatch(id uint, operator string) error {
	batch, err := s.batchRepo.GetByID(id)
	if err != nil {
		return err
	}
	
	s.auditRepo.Create(&models.AuditLog{
		EntityType: "batch",
		EntityID:   batch.ID,
		Action:     "delete",
		Operator:   operator,
		OldValue:   fmt.Sprintf("Code: %s, Name: %s", batch.BatchCode, batch.BatchName),
	})
	
	return s.batchRepo.Delete(id)
}

type VehicleService struct {
	vehicleRepo *repositories.VehicleRepository
	auditRepo   *repositories.AuditLogRepository
}

func NewVehicleService(vehicleRepo *repositories.VehicleRepository, auditRepo *repositories.AuditLogRepository) *VehicleService {
	return &VehicleService{
		vehicleRepo: vehicleRepo,
		auditRepo:   auditRepo,
	}
}

func (s *VehicleService) CreateVehicle(dto schemas.VehicleCreateDTO, operator string) (*models.Vehicle, error) {
	existing, _ := s.vehicleRepo.GetByCode(dto.VehicleCode)
	if existing != nil {
		return nil, errors.New("vehicle code already exists")
	}
	
	vehicle := models.Vehicle{
		VehicleCode:  dto.VehicleCode,
		VehicleType:  dto.VehicleType,
		PlateNumber:  dto.PlateNumber,
		Capacity:     dto.Capacity,
		Status:       "available",
		PurchaseDate: dto.PurchaseDate,
		DriverName:   dto.DriverName,
		DriverPhone:  dto.DriverPhone,
		Remarks:      dto.Remarks,
	}
	
	if err := s.vehicleRepo.Create(&vehicle); err != nil {
		return nil, err
	}
	
	s.auditRepo.Create(&models.AuditLog{
		EntityType: "vehicle",
		EntityID:   vehicle.ID,
		Action:     "create",
		Operator:   operator,
		NewValue:   fmt.Sprintf("Code: %s, Type: %s, Capacity: %d", vehicle.VehicleCode, vehicle.VehicleType, vehicle.Capacity),
	})
	
	return &vehicle, nil
}

func (s *VehicleService) GetVehicle(id uint) (*models.Vehicle, error) {
	return s.vehicleRepo.GetByID(id)
}

func (s *VehicleService) ListVehicles(page, pageSize int) ([]models.Vehicle, int64, error) {
	return s.vehicleRepo.List(page, pageSize)
}

func (s *VehicleService) UpdateVehicle(id uint, dto schemas.VehicleUpdateDTO, operator string) (*models.Vehicle, error) {
	vehicle, err := s.vehicleRepo.GetByID(id)
	if err != nil {
		return nil, err
	}
	
	if dto.VehicleType != "" {
		vehicle.VehicleType = dto.VehicleType
	}
	if dto.PlateNumber != "" {
		vehicle.PlateNumber = dto.PlateNumber
	}
	if dto.Capacity > 0 {
		vehicle.Capacity = dto.Capacity
	}
	if dto.Status != "" {
		vehicle.Status = dto.Status
	}
	if !dto.PurchaseDate.IsZero() {
		vehicle.PurchaseDate = dto.PurchaseDate
	}
	if dto.DriverName != "" {
		vehicle.DriverName = dto.DriverName
	}
	if dto.DriverPhone != "" {
		vehicle.DriverPhone = dto.DriverPhone
	}
	if dto.Remarks != "" {
		vehicle.Remarks = dto.Remarks
	}
	
	if err := s.vehicleRepo.Update(vehicle); err != nil {
		return nil, err
	}
	
	return vehicle, nil
}

func (s *VehicleService) DeleteVehicle(id uint, operator string) error {
	vehicle, err := s.vehicleRepo.GetByID(id)
	if err != nil {
		return err
	}
	
	s.auditRepo.Create(&models.AuditLog{
		EntityType: "vehicle",
		EntityID:   vehicle.ID,
		Action:     "delete",
		Operator:   operator,
		OldValue:   fmt.Sprintf("Code: %s, Type: %s", vehicle.VehicleCode, vehicle.VehicleType),
	})
	
	return s.vehicleRepo.Delete(id)
}

func (s *VehicleService) GetAvailableVehicles() ([]models.Vehicle, error) {
	return s.vehicleRepo.GetAvailable()
}

type DriverService struct {
	driverRepo *repositories.DriverRepository
	auditRepo  *repositories.AuditLogRepository
}

func NewDriverService(driverRepo *repositories.DriverRepository, auditRepo *repositories.AuditLogRepository) *DriverService {
	return &DriverService{
		driverRepo: driverRepo,
		auditRepo:  auditRepo,
	}
}

func (s *DriverService) CreateDriver(dto schemas.DriverCreateDTO, operator string) (*models.Driver, error) {
	existing, _ := s.driverRepo.GetByCode(dto.DriverCode)
	if existing != nil {
		return nil, errors.New("driver code already exists")
	}
	
	driver := models.Driver{
		DriverCode: dto.DriverCode,
		Name:       dto.Name,
		Phone:      dto.Phone,
		LicenseNo:  dto.LicenseNo,
		Status:     "active",
		HireDate:   dto.HireDate,
		Remarks:    dto.Remarks,
	}
	
	if err := s.driverRepo.Create(&driver); err != nil {
		return nil, err
	}
	
	s.auditRepo.Create(&models.AuditLog{
		EntityType: "driver",
		EntityID:   driver.ID,
		Action:     "create",
		Operator:   operator,
		NewValue:   fmt.Sprintf("Code: %s, Name: %s", driver.DriverCode, driver.Name),
	})
	
	return &driver, nil
}

func (s *DriverService) GetDriver(id uint) (*models.Driver, error) {
	return s.driverRepo.GetByID(id)
}

func (s *DriverService) ListDrivers(page, pageSize int) ([]models.Driver, int64, error) {
	return s.driverRepo.List(page, pageSize)
}

func (s *DriverService) UpdateDriver(id uint, dto schemas.DriverUpdateDTO, operator string) (*models.Driver, error) {
	driver, err := s.driverRepo.GetByID(id)
	if err != nil {
		return nil, err
	}
	
	if dto.Name != "" {
		driver.Name = dto.Name
	}
	if dto.Phone != "" {
		driver.Phone = dto.Phone
	}
	if dto.LicenseNo != "" {
		driver.LicenseNo = dto.LicenseNo
	}
	if dto.Status != "" {
		driver.Status = dto.Status
	}
	if !dto.HireDate.IsZero() {
		driver.HireDate = dto.HireDate
	}
	if dto.Remarks != "" {
		driver.Remarks = dto.Remarks
	}
	
	if err := s.driverRepo.Update(driver); err != nil {
		return nil, err
	}
	
	return driver, nil
}

func (s *DriverService) DeleteDriver(id uint, operator string) error {
	driver, err := s.driverRepo.GetByID(id)
	if err != nil {
		return err
	}
	
	s.auditRepo.Create(&models.AuditLog{
		EntityType: "driver",
		EntityID:   driver.ID,
		Action:     "delete",
		Operator:   operator,
		OldValue:   fmt.Sprintf("Code: %s, Name: %s", driver.DriverCode, driver.Name),
	})
	
	return s.driverRepo.Delete(id)
}
