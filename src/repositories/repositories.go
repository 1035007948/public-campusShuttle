package repositories

import (
	"shuttle-bus-management/src/models"
	"gorm.io/gorm"
	"time"
)

type ShuttleRouteRepository struct {
	db *gorm.DB
}

func NewShuttleRouteRepository(db *gorm.DB) *ShuttleRouteRepository {
	return &ShuttleRouteRepository{db: db}
}

func (r *ShuttleRouteRepository) Create(route *models.ShuttleRoute) error {
	return r.db.Create(route).Error
}

func (r *ShuttleRouteRepository) GetByID(id uint) (*models.ShuttleRoute, error) {
	var route models.ShuttleRoute
	err := r.db.First(&route, id).Error
	if err != nil {
		return nil, err
	}
	return &route, nil
}

func (r *ShuttleRouteRepository) GetByCode(code string) (*models.ShuttleRoute, error) {
	var route models.ShuttleRoute
	err := r.db.Where("code = ?", code).First(&route).Error
	if err != nil {
		return nil, err
	}
	return &route, nil
}

func (r *ShuttleRouteRepository) List(page, pageSize int) ([]models.ShuttleRoute, int64, error) {
	var routes []models.ShuttleRoute
	var total int64
	
	r.db.Model(&models.ShuttleRoute{}).Count(&total)
	
	offset := (page - 1) * pageSize
	err := r.db.Offset(offset).Limit(pageSize).Find(&routes).Error
	
	return routes, total, err
}

func (r *ShuttleRouteRepository) Update(route *models.ShuttleRoute) error {
	return r.db.Save(route).Error
}

func (r *ShuttleRouteRepository) Delete(id uint) error {
	return r.db.Delete(&models.ShuttleRoute{}, id).Error
}

func (r *ShuttleRouteRepository) BatchGet(ids []uint) ([]models.ShuttleRoute, error) {
	var routes []models.ShuttleRoute
	err := r.db.Where("id IN ?", ids).Find(&routes).Error
	return routes, err
}

type WaitingStationRepository struct {
	db *gorm.DB
}

func NewWaitingStationRepository(db *gorm.DB) *WaitingStationRepository {
	return &WaitingStationRepository{db: db}
}

func (r *WaitingStationRepository) Create(station *models.WaitingStation) error {
	return r.db.Create(station).Error
}

func (r *WaitingStationRepository) GetByID(id uint) (*models.WaitingStation, error) {
	var station models.WaitingStation
	err := r.db.First(&station, id).Error
	if err != nil {
		return nil, err
	}
	return &station, nil
}

func (r *WaitingStationRepository) GetByCode(code string) (*models.WaitingStation, error) {
	var station models.WaitingStation
	err := r.db.Where("code = ?", code).First(&station).Error
	if err != nil {
		return nil, err
	}
	return &station, nil
}

func (r *WaitingStationRepository) List(page, pageSize int) ([]models.WaitingStation, int64, error) {
	var stations []models.WaitingStation
	var total int64
	
	r.db.Model(&models.WaitingStation{}).Count(&total)
	
	offset := (page - 1) * pageSize
	err := r.db.Offset(offset).Limit(pageSize).Find(&stations).Error
	
	return stations, total, err
}

func (r *WaitingStationRepository) ListByRouteID(routeID uint) ([]models.WaitingStation, error) {
	var stations []models.WaitingStation
	err := r.db.Where("route_id = ?", routeID).Order("sequence ASC").Find(&stations).Error
	return stations, err
}

func (r *WaitingStationRepository) Update(station *models.WaitingStation) error {
	return r.db.Save(station).Error
}

func (r *WaitingStationRepository) Delete(id uint) error {
	return r.db.Delete(&models.WaitingStation{}, id).Error
}

func (r *WaitingStationRepository) BatchCreate(stations []models.WaitingStation) error {
	return r.db.Create(&stations).Error
}

func (r *WaitingStationRepository) BatchGetByCodes(codes []string) ([]models.WaitingStation, error) {
	var stations []models.WaitingStation
	err := r.db.Where("code IN ?", codes).Find(&stations).Error
	return stations, err
}

type VehicleCapacityRepository struct {
	db *gorm.DB
}

func NewVehicleCapacityRepository(db *gorm.DB) *VehicleCapacityRepository {
	return &VehicleCapacityRepository{db: db}
}

func (r *VehicleCapacityRepository) Create(capacity *models.VehicleCapacity) error {
	return r.db.Create(capacity).Error
}

func (r *VehicleCapacityRepository) GetByID(id uint) (*models.VehicleCapacity, error) {
	var capacity models.VehicleCapacity
	err := r.db.First(&capacity, id).Error
	if err != nil {
		return nil, err
	}
	return &capacity, nil
}

func (r *VehicleCapacityRepository) GetByCode(code string) (*models.VehicleCapacity, error) {
	var capacity models.VehicleCapacity
	err := r.db.Where("code = ?", code).First(&capacity).Error
	if err != nil {
		return nil, err
	}
	return &capacity, nil
}

func (r *VehicleCapacityRepository) List(page, pageSize int) ([]models.VehicleCapacity, int64, error) {
	var capacities []models.VehicleCapacity
	var total int64
	
	r.db.Model(&models.VehicleCapacity{}).Count(&total)
	
	offset := (page - 1) * pageSize
	err := r.db.Offset(offset).Limit(pageSize).Find(&capacities).Error
	
	return capacities, total, err
}

func (r *VehicleCapacityRepository) Update(capacity *models.VehicleCapacity) error {
	return r.db.Save(capacity).Error
}

func (r *VehicleCapacityRepository) Delete(id uint) error {
	return r.db.Delete(&models.VehicleCapacity{}, id).Error
}

func (r *VehicleCapacityRepository) GetActive() ([]models.VehicleCapacity, error) {
	var capacities []models.VehicleCapacity
	err := r.db.Where("status = ?", "active").Find(&capacities).Error
	return capacities, err
}

type QueueCountRepository struct {
	db *gorm.DB
}

func NewQueueCountRepository(db *gorm.DB) *QueueCountRepository {
	return &QueueCountRepository{db: db}
}

func (r *QueueCountRepository) Create(queue *models.QueueCount) error {
	return r.db.Create(queue).Error
}

func (r *QueueCountRepository) GetByID(id uint) (*models.QueueCount, error) {
	var queue models.QueueCount
	err := r.db.First(&queue, id).Error
	if err != nil {
		return nil, err
	}
	return &queue, nil
}

func (r *QueueCountRepository) List(page, pageSize int) ([]models.QueueCount, int64, error) {
	var queues []models.QueueCount
	var total int64
	
	r.db.Model(&models.QueueCount{}).Count(&total)
	
	offset := (page - 1) * pageSize
	err := r.db.Offset(offset).Limit(pageSize).Find(&queues).Error
	
	return queues, total, err
}

func (r *QueueCountRepository) GetByStationID(stationID uint) ([]models.QueueCount, error) {
	var queues []models.QueueCount
	err := r.db.Where("station_id = ?", stationID).Order("recorded_at DESC").Find(&queues).Error
	return queues, err
}

func (r *QueueCountRepository) GetLatestByStationID(stationID uint) (*models.QueueCount, error) {
	var queue models.QueueCount
	err := r.db.Where("station_id = ?", stationID).Order("recorded_at DESC").First(&queue).Error
	if err != nil {
		return nil, err
	}
	return &queue, nil
}

func (r *QueueCountRepository) GetByDateRange(startDate, endDate time.Time, routeID, batchID uint) ([]models.QueueCount, error) {
	var queues []models.QueueCount
	query := r.db.Where("recorded_at BETWEEN ? AND ?", startDate, endDate)
	
	if routeID > 0 {
		query = query.Joins("JOIN waiting_stations ON waiting_stations.id = queue_counts.station_id").Where("waiting_stations.route_id = ?", routeID)
	}
	if batchID > 0 {
		query = query.Where("batch_id = ?", batchID)
	}
	
	err := query.Find(&queues).Error
	return queues, err
}

func (r *QueueCountRepository) Update(queue *models.QueueCount) error {
	return r.db.Save(queue).Error
}

func (r *QueueCountRepository) Delete(id uint) error {
	return r.db.Delete(&models.QueueCount{}, id).Error
}

type TemporaryVehicleRepository struct {
	db *gorm.DB
}

func NewTemporaryVehicleRepository(db *gorm.DB) *TemporaryVehicleRepository {
	return &TemporaryVehicleRepository{db: db}
}

func (r *TemporaryVehicleRepository) Create(vehicle *models.TemporaryVehicle) error {
	return r.db.Create(vehicle).Error
}

func (r *TemporaryVehicleRepository) GetByID(id uint) (*models.TemporaryVehicle, error) {
	var vehicle models.TemporaryVehicle
	err := r.db.First(&vehicle, id).Error
	if err != nil {
		return nil, err
	}
	return &vehicle, nil
}

func (r *TemporaryVehicleRepository) GetByCode(code string) (*models.TemporaryVehicle, error) {
	var vehicle models.TemporaryVehicle
	err := r.db.Where("code = ?", code).First(&vehicle).Error
	if err != nil {
		return nil, err
	}
	return &vehicle, nil
}

func (r *TemporaryVehicleRepository) List(page, pageSize int) ([]models.TemporaryVehicle, int64, error) {
	var vehicles []models.TemporaryVehicle
	var total int64
	
	r.db.Model(&models.TemporaryVehicle{}).Count(&total)
	
	offset := (page - 1) * pageSize
	err := r.db.Offset(offset).Limit(pageSize).Find(&vehicles).Error
	
	return vehicles, total, err
}

func (r *TemporaryVehicleRepository) ListByRouteID(routeID uint) ([]models.TemporaryVehicle, error) {
	var vehicles []models.TemporaryVehicle
	err := r.db.Where("route_id = ?", routeID).Find(&vehicles).Error
	return vehicles, err
}

func (r *TemporaryVehicleRepository) ListByStatus(status string) ([]models.TemporaryVehicle, error) {
	var vehicles []models.TemporaryVehicle
	err := r.db.Where("status = ?", status).Find(&vehicles).Error
	return vehicles, err
}

func (r *TemporaryVehicleRepository) Update(vehicle *models.TemporaryVehicle) error {
	return r.db.Save(vehicle).Error
}

func (r *TemporaryVehicleRepository) Delete(id uint) error {
	return r.db.Delete(&models.TemporaryVehicle{}, id).Error
}

type DepartureTimeRepository struct {
	db *gorm.DB
}

func NewDepartureTimeRepository(db *gorm.DB) *DepartureTimeRepository {
	return &DepartureTimeRepository{db: db}
}

func (r *DepartureTimeRepository) Create(departure *models.DepartureTime) error {
	return r.db.Create(departure).Error
}

func (r *DepartureTimeRepository) GetByID(id uint) (*models.DepartureTime, error) {
	var departure models.DepartureTime
	err := r.db.First(&departure, id).Error
	if err != nil {
		return nil, err
	}
	return &departure, nil
}

func (r *DepartureTimeRepository) List(page, pageSize int) ([]models.DepartureTime, int64, error) {
	var departures []models.DepartureTime
	var total int64
	
	r.db.Model(&models.DepartureTime{}).Count(&total)
	
	offset := (page - 1) * pageSize
	err := r.db.Offset(offset).Limit(pageSize).Find(&departures).Error
	
	return departures, total, err
}

func (r *DepartureTimeRepository) ListByRouteID(routeID uint) ([]models.DepartureTime, error) {
	var departures []models.DepartureTime
	err := r.db.Where("route_id = ?", routeID).Order("sequence ASC").Find(&departures).Error
	return departures, err
}

func (r *DepartureTimeRepository) Update(departure *models.DepartureTime) error {
	return r.db.Save(departure).Error
}

func (r *DepartureTimeRepository) Delete(id uint) error {
	return r.db.Delete(&models.DepartureTime{}, id).Error
}

func (r *DepartureTimeRepository) CalculateInterval(routeID uint) (int, error) {
	var departures []models.DepartureTime
	err := r.db.Where("route_id = ?", routeID).Order("departure_time ASC").Find(&departures).Error
	if err != nil || len(departures) < 2 {
		return 0, err
	}
	
	firstTime := departures[0].DepartureTime
	lastTime := departures[len(departures)-1].DepartureTime
	
	if len(departures) > 1 {
		return len(departures), nil
	}
	
	return 15, nil
}

type RideFeedbackRepository struct {
	db *gorm.DB
}

func NewRideFeedbackRepository(db *gorm.DB) *RideFeedbackRepository {
	return &RideFeedbackRepository{db: db}
}

func (r *RideFeedbackRepository) Create(feedback *models.RideFeedback) error {
	return r.db.Create(feedback).Error
}

func (r *RideFeedbackRepository) GetByID(id uint) (*models.RideFeedback, error) {
	var feedback models.RideFeedback
	err := r.db.First(&feedback, id).Error
	if err != nil {
		return nil, err
	}
	return &feedback, nil
}

func (r *RideFeedbackRepository) List(page, pageSize int) ([]models.RideFeedback, int64, error) {
	var feedbacks []models.RideFeedback
	var total int64
	
	r.db.Model(&models.RideFeedback{}).Count(&total)
	
	offset := (page - 1) * pageSize
	err := r.db.Offset(offset).Limit(pageSize).Find(&feedbacks).Error
	
	return feedbacks, total, err
}

func (r *RideFeedbackRepository) ListByRouteID(routeID uint) ([]models.RideFeedback, error) {
	var feedbacks []models.RideFeedback
	err := r.db.Where("route_id = ?", routeID).Find(&feedbacks).Error
	return feedbacks, err
}

func (r *RideFeedbackRepository) Update(feedback *models.RideFeedback) error {
	return r.db.Save(feedback).Error
}

func (r *RideFeedbackRepository) Delete(id uint) error {
	return r.db.Delete(&models.RideFeedback{}, id).Error
}

type StatusTransitionRepository struct {
	db *gorm.DB
}

func NewStatusTransitionRepository(db *gorm.DB) *StatusTransitionRepository {
	return &StatusTransitionRepository{db: db}
}

func (r *StatusTransitionRepository) Create(transition *models.StatusTransition) error {
	return r.db.Create(transition).Error
}

func (r *StatusTransitionRepository) GetByEntity(entityType string, entityID uint) ([]models.StatusTransition, error) {
	var transitions []models.StatusTransition
	err := r.db.Where("entity_type = ? AND entity_id = ?", entityType, entityID).Order("created_at DESC").Find(&transitions).Error
	return transitions, err
}

func (r *StatusTransitionRepository) List(page, pageSize int) ([]models.StatusTransition, int64, error) {
	var transitions []models.StatusTransition
	var total int64
	
	r.db.Model(&models.StatusTransition{}).Count(&total)
	
	offset := (page - 1) * pageSize
	err := r.db.Offset(offset).Limit(pageSize).Order("created_at DESC").Find(&transitions).Error
	
	return transitions, total, err
}

type RuleConfigRepository struct {
	db *gorm.DB
}

func NewRuleConfigRepository(db *gorm.DB) *RuleConfigRepository {
	return &RuleConfigRepository{db: db}
}

func (r *RuleConfigRepository) Create(rule *models.RuleConfig) error {
	return r.db.Create(rule).Error
}

func (r *RuleConfigRepository) GetByID(id uint) (*models.RuleConfig, error) {
	var rule models.RuleConfig
	err := r.db.First(&rule, id).Error
	if err != nil {
		return nil, err
	}
	return &rule, nil
}

func (r *RuleConfigRepository) GetByCode(code string) (*models.RuleConfig, error) {
	var rule models.RuleConfig
	err := r.db.Where("rule_code = ?", code).First(&rule).Error
	if err != nil {
		return nil, err
	}
	return &rule, nil
}

func (r *RuleConfigRepository) List(page, pageSize int) ([]models.RuleConfig, int64, error) {
	var rules []models.RuleConfig
	var total int64
	
	r.db.Model(&models.RuleConfig{}).Count(&total)
	
	offset := (page - 1) * pageSize
	err := r.db.Offset(offset).Limit(pageSize).Find(&rules).Error
	
	return rules, total, err
}

func (r *RuleConfigRepository) GetActiveRules() ([]models.RuleConfig, error) {
	var rules []models.RuleConfig
	err := r.db.Where("status = ?", "active").Find(&rules).Error
	return rules, err
}

func (r *RuleConfigRepository) Update(rule *models.RuleConfig) error {
	return r.db.Save(rule).Error
}

func (r *RuleConfigRepository) Delete(id uint) error {
	return r.db.Delete(&models.RuleConfig{}, id).Error
}

type ExceptionEventRepository struct {
	db *gorm.DB
}

func NewExceptionEventRepository(db *gorm.DB) *ExceptionEventRepository {
	return &ExceptionEventRepository{db: db}
}

func (r *ExceptionEventRepository) Create(event *models.ExceptionEvent) error {
	return r.db.Create(event).Error
}

func (r *ExceptionEventRepository) GetByID(id uint) (*models.ExceptionEvent, error) {
	var event models.ExceptionEvent
	err := r.db.First(&event, id).Error
	if err != nil {
		return nil, err
	}
	return &event, nil
}

func (r *ExceptionEventRepository) List(page, pageSize int) ([]models.ExceptionEvent, int64, error) {
	var events []models.ExceptionEvent
	var total int64
	
	r.db.Model(&models.ExceptionEvent{}).Count(&total)
	
	offset := (page - 1) * pageSize
	err := r.db.Offset(offset).Limit(pageSize).Order("created_at DESC").Find(&events).Error
	
	return events, total, err
}

func (r *ExceptionEventRepository) ListByStatus(status string) ([]models.ExceptionEvent, error) {
	var events []models.ExceptionEvent
	err := r.db.Where("status = ?", status).Order("created_at DESC").Find(&events).Error
	return events, err
}

func (r *ExceptionEventRepository) ListPending() ([]models.ExceptionEvent, error) {
	var events []models.ExceptionEvent
	err := r.db.Where("status = ?", "pending").Order("handle_limit ASC").Find(&events).Error
	return events, err
}

func (r *ExceptionEventRepository) Update(event *models.ExceptionEvent) error {
	return r.db.Save(event).Error
}

func (r *ExceptionEventRepository) Delete(id uint) error {
	return r.db.Delete(&models.ExceptionEvent{}, id).Error
}

type AuditLogRepository struct {
	db *gorm.DB
}

func NewAuditLogRepository(db *gorm.DB) *AuditLogRepository {
	return &AuditLogRepository{db: db}
}

func (r *AuditLogRepository) Create(log *models.AuditLog) error {
	return r.db.Create(log).Error
}

func (r *AuditLogRepository) List(page, pageSize int) ([]models.AuditLog, int64, error) {
	var logs []models.AuditLog
	var total int64
	
	r.db.Model(&models.AuditLog{}).Count(&total)
	
	offset := (page - 1) * pageSize
	err := r.db.Offset(offset).Limit(pageSize).Order("created_at DESC").Find(&logs).Error
	
	return logs, total, err
}

func (r *AuditLogRepository) ListByEntity(entityType string, entityID uint) ([]models.AuditLog, error) {
	var logs []models.AuditLog
	err := r.db.Where("entity_type = ? AND entity_id = ?", entityType, entityID).Order("created_at DESC").Find(&logs).Error
	return logs, err
}

func (r *AuditLogRepository) ListByBatchID(batchID uint) ([]models.AuditLog, error) {
	var logs []models.AuditLog
	err := r.db.Where("batch_id = ?", batchID).Order("created_at DESC").Find(&logs).Error
	return logs, err
}

func (r *AuditLogRepository) ListByDateRange(startDate, endDate time.Time) ([]models.AuditLog, error) {
	var logs []models.AuditLog
	err := r.db.Where("created_at BETWEEN ? AND ?", startDate, endDate).Order("created_at DESC").Find(&logs).Error
	return logs, err
}

type QueueSnapshotRepository struct {
	db *gorm.DB
}

func NewQueueSnapshotRepository(db *gorm.DB) *QueueSnapshotRepository {
	return &QueueSnapshotRepository{db: db}
}

func (r *QueueSnapshotRepository) Create(snapshot *models.QueueSnapshot) error {
	return r.db.Create(snapshot).Error
}

func (r *QueueSnapshotRepository) GetByID(id uint) (*models.QueueSnapshot, error) {
	var snapshot models.QueueSnapshot
	err := r.db.First(&snapshot, id).Error
	if err != nil {
		return nil, err
	}
	return &snapshot, nil
}

func (r *QueueSnapshotRepository) List(page, pageSize int) ([]models.QueueSnapshot, int64, error) {
	var snapshots []models.QueueSnapshot
	var total int64
	
	r.db.Model(&models.QueueSnapshot{}).Count(&total)
	
	offset := (page - 1) * pageSize
	err := r.db.Offset(offset).Limit(pageSize).Order("snapshot_time DESC").Find(&snapshots).Error
	
	return snapshots, total, err
}

func (r *QueueSnapshotRepository) ListByStationID(stationID uint) ([]models.QueueSnapshot, error) {
	var snapshots []models.QueueSnapshot
	err := r.db.Where("station_id = ?", stationID).Order("snapshot_time DESC").Find(&snapshots).Error
	return snapshots, err
}

func (r *QueueSnapshotRepository) ListByDateRange(startDate, endDate time.Time) ([]models.QueueSnapshot, error) {
	var snapshots []models.QueueSnapshot
	err := r.db.Where("snapshot_time BETWEEN ? AND ?", startDate, endDate).Order("snapshot_time DESC").Find(&snapshots).Error
	return snapshots, err
}

func (r *QueueSnapshotRepository) GetLatestByStationID(stationID uint) (*models.QueueSnapshot, error) {
	var snapshot models.QueueSnapshot
	err := r.db.Where("station_id = ?", stationID).Order("snapshot_time DESC").First(&snapshot).Error
	if err != nil {
		return nil, err
	}
	return &snapshot, nil
}
