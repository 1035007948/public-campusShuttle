package services

import (
	"shuttle-bus-management/src/models"
	"shuttle-bus-management/src/repositories"
	"shuttle-bus-management/src/schemas"
	"time"
	"errors"
	"encoding/json"
	"fmt"
	"strconv"
	"gorm.io/gorm"
)

type ShuttleRouteService struct {
	routeRepo      *repositories.ShuttleRouteRepository
	stationRepo    *repositories.WaitingStationRepository
	queueRepo      *repositories.QueueCountRepository
	auditRepo      *repositories.AuditLogRepository
	transitionRepo *repositories.StatusTransitionRepository
}

func NewShuttleRouteService(
	routeRepo *repositories.ShuttleRouteRepository,
	stationRepo *repositories.WaitingStationRepository,
	queueRepo *repositories.QueueCountRepository,
	auditRepo *repositories.AuditLogRepository,
	transitionRepo *repositories.StatusTransitionRepository,
) *ShuttleRouteService {
	return &ShuttleRouteService{
		routeRepo:      routeRepo,
		stationRepo:    stationRepo,
		queueRepo:      queueRepo,
		auditRepo:      auditRepo,
		transitionRepo: transitionRepo,
	}
}

func (s *ShuttleRouteService) CreateRoute(dto schemas.ShuttleRouteCreateDTO, operator string) (*models.ShuttleRoute, error) {
	if dto.Code == "" {
		return nil, errors.New("route code is required")
	}
	
	existing, _ := s.routeRepo.GetByCode(dto.Code)
	if existing != nil {
		return nil, errors.New("route code already exists")
	}
	
	route := models.ShuttleRoute{
		Code:        dto.Code,
		Name:        dto.Name,
		Status:      "draft",
		Responsible: dto.Responsible,
		StartTime:   dto.StartTime,
		EndTime:     dto.EndTime,
		RouteDesc:   dto.RouteDesc,
		BatchID:     dto.BatchID,
		Remarks:     dto.Remarks,
	}
	
	if err := s.routeRepo.Create(&route); err != nil {
		return nil, err
	}
	
	s.auditRepo.Create(&models.AuditLog{
		EntityType: "shuttle_route",
		EntityID:   route.ID,
		Action:     "create",
		Operator:   operator,
		NewValue:   fmt.Sprintf("Code: %s, Name: %s", route.Code, route.Name),
	})
	
	return &route, nil
}

func (s *ShuttleRouteService) GetRoute(id uint) (*models.ShuttleRoute, error) {
	return s.routeRepo.GetByID(id)
}

func (s *ShuttleRouteService) ListRoutes(page, pageSize int) ([]models.ShuttleRoute, int64, error) {
	return s.routeRepo.List(page, pageSize)
}

func (s *ShuttleRouteService) UpdateRoute(id uint, dto schemas.ShuttleRouteUpdateDTO, operator string) (*models.ShuttleRoute, error) {
	route, err := s.routeRepo.GetByID(id)
	if err != nil {
		return nil, err
	}
	
	oldValue, _ := json.Marshal(route)
	
	if dto.Name != "" {
		route.Name = dto.Name
	}
	if dto.Status != "" {
		route.Status = dto.Status
	}
	if dto.Responsible != "" {
		route.Responsible = dto.Responsible
	}
	if dto.StartTime != "" {
		route.StartTime = dto.StartTime
	}
	if dto.EndTime != "" {
		route.EndTime = dto.EndTime
	}
	if dto.RouteDesc != "" {
		route.RouteDesc = dto.RouteDesc
	}
	if dto.BatchID > 0 {
		route.BatchID = dto.BatchID
	}
	if dto.Remarks != "" {
		route.Remarks = dto.Remarks
	}
	
	if err := s.routeRepo.Update(route); err != nil {
		return nil, err
	}
	
	newValue, _ := json.Marshal(route)
	s.auditRepo.Create(&models.AuditLog{
		EntityType: "shuttle_route",
		EntityID:   route.ID,
		Action:     "update",
		Operator:   operator,
		OldValue:   string(oldValue),
		NewValue:   string(newValue),
	})
	
	return route, nil
}

func (s *ShuttleRouteService) DeleteRoute(id uint, operator string) error {
	route, err := s.routeRepo.GetByID(id)
	if err != nil {
		return err
	}
	
	s.auditRepo.Create(&models.AuditLog{
		EntityType: "shuttle_route",
		EntityID:   route.ID,
		Action:     "delete",
		Operator:   operator,
		OldValue:   fmt.Sprintf("Code: %s, Name: %s", route.Code, route.Name),
	})
	
	return s.routeRepo.Delete(id)
}

type WaitingStationService struct {
	stationRepo    *repositories.WaitingStationRepository
	routeRepo      *repositories.ShuttleRouteRepository
	queueRepo      *repositories.QueueCountRepository
	auditRepo      *repositories.AuditLogRepository
	transitionRepo *repositories.StatusTransitionRepository
}

func NewWaitingStationService(
	stationRepo *repositories.WaitingStationRepository,
	routeRepo *repositories.ShuttleRouteRepository,
	queueRepo *repositories.QueueCountRepository,
	auditRepo *repositories.AuditLogRepository,
	transitionRepo *repositories.StatusTransitionRepository,
) *WaitingStationService {
	return &WaitingStationService{
		stationRepo:    stationRepo,
		routeRepo:      routeRepo,
		queueRepo:      queueRepo,
		auditRepo:      auditRepo,
		transitionRepo: transitionRepo,
	}
}

func (s *WaitingStationService) ValidateStationImport(dto schemas.StationImportDTO) error {
	if dto.Code == "" {
		return errors.New("station code is required")
	}
	if dto.Name == "" {
		return errors.New("station name is required")
	}
	if dto.RouteID == 0 {
		return errors.New("route ID is required")
	}
	
	_, err := s.routeRepo.GetByID(dto.RouteID)
	if err != nil {
		return errors.New("route not found")
	}
	
	existing, _ := s.stationRepo.GetByCode(dto.Code)
	if existing != nil {
		return errors.New("station code already exists")
	}
	
	return nil
}

func (s *WaitingStationService) ImportStations(dtos []schemas.StationImportDTO, batchID uint, operator string) schemas.StationImportBatchResult {
	result := schemas.StationImportBatchResult{
		TotalCount: len(dtos),
		Results:    make([]schemas.StationImportResult, 0),
	}
	
	validStations := make([]models.WaitingStation, 0)
	
	for i, dto := range dtos {
		importResult := schemas.StationImportResult{
			Index: i + 1,
			Code:  dto.Code,
			Name:  dto.Name,
		}
		
		if err := s.ValidateStationImport(dto); err != nil {
			importResult.Valid = false
			importResult.ErrorMsg = err.Error()
		} else {
			importResult.Valid = true
			validStations = append(validStations, models.WaitingStation{
				Code:        dto.Code,
				Name:        dto.Name,
				Status:      "draft",
				Location:    dto.Location,
				Sequence:    dto.Sequence,
				RouteID:     dto.RouteID,
				BatchID:     batchID,
			})
		}
		
		result.Results = append(result.Results, importResult)
		
		if importResult.Valid {
			result.ValidCount++
		} else {
			result.InvalidCount++
		}
	}
	
	if len(validStations) > 0 {
		s.stationRepo.BatchCreate(validStations)
		
		for _, station := range validStations {
			s.auditRepo.Create(&models.AuditLog{
				EntityType: "waiting_station",
				EntityID:   station.ID,
				Action:     "import",
				Operator:   operator,
				NewValue:   fmt.Sprintf("Code: %s, Name: %s", station.Code, station.Name),
				BatchID:    batchID,
			})
		}
	}
	
	return result
}

func (s *WaitingStationService) CreateStation(dto schemas.WaitingStationCreateDTO, operator string) (*models.WaitingStation, error) {
	if dto.Code == "" {
		return nil, errors.New("station code is required")
	}
	if dto.Name == "" {
		return nil, errors.New("station name is required")
	}
	if dto.RouteID == 0 {
		return nil, errors.New("route ID is required")
	}
	
	existing, _ := s.stationRepo.GetByCode(dto.Code)
	if existing != nil {
		return nil, errors.New("station code already exists")
	}
	
	_, err := s.routeRepo.GetByID(dto.RouteID)
	if err != nil {
		return nil, errors.New("route not found")
	}
	
	station := models.WaitingStation{
		Code:        dto.Code,
		Name:        dto.Name,
		Status:      "draft",
		Responsible: dto.Responsible,
		Location:    dto.Location,
		Sequence:    dto.Sequence,
		RouteID:     dto.RouteID,
		BatchID:     dto.BatchID,
		Remarks:     dto.Remarks,
	}
	
	if err := s.stationRepo.Create(&station); err != nil {
		return nil, err
	}
	
	s.auditRepo.Create(&models.AuditLog{
		EntityType: "waiting_station",
		EntityID:   station.ID,
		Action:     "create",
		Operator:   operator,
		NewValue:   fmt.Sprintf("Code: %s, Name: %s", station.Code, station.Name),
	})
	
	return &station, nil
}

func (s *WaitingStationService) GetStation(id uint) (*models.WaitingStation, error) {
	return s.stationRepo.GetByID(id)
}

func (s *WaitingStationService) ListStations(page, pageSize int) ([]models.WaitingStation, int64, error) {
	return s.stationRepo.List(page, pageSize)
}

func (s *WaitingStationService) ListStationsByRouteID(routeID uint) ([]models.WaitingStation, error) {
	return s.stationRepo.ListByRouteID(routeID)
}

func (s *WaitingStationService) UpdateStation(id uint, dto schemas.WaitingStationUpdateDTO, operator string) (*models.WaitingStation, error) {
	station, err := s.stationRepo.GetByID(id)
	if err != nil {
		return nil, err
	}
	
	oldValue, _ := json.Marshal(station)
	
	if dto.Name != "" {
		station.Name = dto.Name
	}
	if dto.Status != "" {
		station.Status = dto.Status
	}
	if dto.Responsible != "" {
		station.Responsible = dto.Responsible
	}
	if dto.Location != "" {
		station.Location = dto.Location
	}
	if dto.Sequence > 0 {
		station.Sequence = dto.Sequence
	}
	if dto.RouteID > 0 {
		station.RouteID = dto.RouteID
	}
	if dto.BatchID > 0 {
		station.BatchID = dto.BatchID
	}
	if dto.Remarks != "" {
		station.Remarks = dto.Remarks
	}
	
	if err := s.stationRepo.Update(station); err != nil {
		return nil, err
	}
	
	newValue, _ := json.Marshal(station)
	s.auditRepo.Create(&models.AuditLog{
		EntityType: "waiting_station",
		EntityID:   station.ID,
		Action:     "update",
		Operator:   operator,
		OldValue:   string(oldValue),
		NewValue:   string(newValue),
	})
	
	return station, nil
}

func (s *WaitingStationService) DeleteStation(id uint, operator string) error {
	station, err := s.stationRepo.GetByID(id)
	if err != nil {
		return err
	}
	
	s.auditRepo.Create(&models.AuditLog{
		EntityType: "waiting_station",
		EntityID:   station.ID,
		Action:     "delete",
		Operator:   operator,
		OldValue:   fmt.Sprintf("Code: %s, Name: %s", station.Code, station.Name),
	})
	
	return s.stationRepo.Delete(id)
}

type QueuePredictionService struct {
	stationRepo *repositories.WaitingStationRepository
	queueRepo   *repositories.QueueCountRepository
	routeRepo   *repositories.ShuttleRouteRepository
}

func NewQueuePredictionService(
	stationRepo *repositories.WaitingStationRepository,
	queueRepo *repositories.QueueCountRepository,
	routeRepo *repositories.ShuttleRouteRepository,
) *QueuePredictionService {
	return &QueuePredictionService{
		stationRepo: stationRepo,
		queueRepo:   queueRepo,
		routeRepo:   routeRepo,
	}
}

func (s *QueuePredictionService) PredictQueue(dto schemas.QueuePredictionDTO) (*schemas.QueuePredictionResponse, error) {
	station, err := s.stationRepo.GetByID(dto.StationID)
	if err != nil {
		return nil, errors.New("station not found")
	}
	
	route, err := s.routeRepo.GetByID(station.RouteID)
	if err != nil {
		return nil, errors.New("route not found")
	}
	
	if route.Status != "confirmed" {
		return nil, errors.New("route must be confirmed before prediction")
	}
	
	queues, err := s.queueRepo.GetByStationID(dto.StationID)
	if err != nil {
		return nil, err
	}
	
	baseCount := 0
	if len(queues) > 0 {
		recentQueues := queues
		if len(recentQueues) > 10 {
			recentQueues = recentQueues[:10]
		}
		sum := 0
		for _, q := range recentQueues {
			sum += q.Count
		}
		baseCount = sum / len(recentQueues)
	}
	
	currentHour := time.Now().Hour()
	trendFactor := 1.0
	if dto.TargetHour == currentHour {
		trendFactor = 1.2
	} else if dto.TargetHour > currentHour {
		trendFactor = 0.9
	} else {
		trendFactor = 0.8
	}
	
	predictedCount := int(float64(baseCount) * trendFactor)
	if predictedCount < 0 {
		predictedCount = 0
	}
	
	confidence := 0.75
	if len(queues) > 20 {
		confidence = 0.9
	} else if len(queues) > 10 {
		confidence = 0.85
	}
	
	return &schemas.QueuePredictionResponse{
		StationID:      dto.StationID,
		PredictedCount: predictedCount,
		Confidence:     confidence,
		BaseCount:      baseCount,
		TrendFactor:    trendFactor,
	}, nil
}

func (s *QueuePredictionService) ValidatePredictionInput(dto schemas.QueuePredictionDTO) error {
	if dto.StationID == 0 {
		return errors.New("station ID is required")
	}
	if dto.TargetHour < 0 || dto.TargetHour > 23 {
		return errors.New("target hour must be between 0 and 23")
	}
	
	_, err := s.stationRepo.GetByID(dto.StationID)
	if err != nil {
		return errors.New("station not found")
	}
	
	station, _ := s.stationRepo.GetByID(dto.StationID)
	route, _ := s.routeRepo.GetByID(station.RouteID)
	
	queues, _ := s.queueRepo.GetByStationID(dto.StationID)
	if len(queues) == 0 && route.Status != "confirmed" {
		return errors.New("insufficient data and route not confirmed - can only save as draft")
	}
	
	return nil
}

type AdditionalVehicleService struct {
	stationRepo      *repositories.WaitingStationRepository
	queueRepo        *repositories.QueueCountRepository
	routeRepo        *repositories.ShuttleRouteRepository
	vehicleRepo      *repositories.VehicleCapacityRepository
	tempVehicleRepo *repositories.TemporaryVehicleRepository
	departureRepo   *repositories.DepartureTimeRepository
	ruleRepo         *repositories.RuleConfigRepository
	exceptionRepo    *repositories.ExceptionEventRepository
}

func NewAdditionalVehicleService(
	stationRepo *repositories.WaitingStationRepository,
	queueRepo *repositories.QueueCountRepository,
	routeRepo *repositories.ShuttleRouteRepository,
	vehicleRepo *repositories.VehicleCapacityRepository,
	tempVehicleRepo *repositories.TemporaryVehicleRepository,
	departureRepo *repositories.DepartureTimeRepository,
	ruleRepo *repositories.RuleConfigRepository,
	exceptionRepo *repositories.ExceptionEventRepository,
) *AdditionalVehicleService {
	return &AdditionalVehicleService{
		stationRepo:      stationRepo,
		queueRepo:        queueRepo,
		routeRepo:        routeRepo,
		vehicleRepo:      vehicleRepo,
		tempVehicleRepo: tempVehicleRepo,
		departureRepo:   departureRepo,
		ruleRepo:         ruleRepo,
		exceptionRepo:   exceptionRepo,
	}
}

func (s *AdditionalVehicleService) CalculateSuggestion(dto schemas.AdditionalVehicleSuggestionDTO) (*schemas.AdditionalVehicleSuggestionResponse, error) {
	station, err := s.stationRepo.GetByID(dto.StationID)
	if err != nil {
		return nil, errors.New("station not found")
	}
	
	queue, err := s.queueRepo.GetLatestByStationID(dto.StationID)
	if err != nil {
		return nil, errors.New("no queue data available")
	}
	
	vehicles, err := s.vehicleRepo.GetActive()
	if err != nil || len(vehicles) == 0 {
		return nil, errors.New("no active vehicles available")
	}
	
	avgCapacity := 0
	for _, v := range vehicles {
		avgCapacity += v.Capacity
	}
	avgCapacity = avgCapacity / len(vehicles)
	
	interval, _ := s.departureRepo.CalculateInterval(dto.RouteID)
	if interval == 0 {
		interval = 15
	}
	
	histLoadRate := 0.85
	rule, err := s.ruleRepo.GetByCode("HIST_LOAD_RATE")
	if err == nil && rule.RuleValue != "" {
		if rate, err := strconv.ParseFloat(rule.RuleValue, 64); err == nil {
			histLoadRate = rate
		}
	}
	
	availableCapacity := float64(avgCapacity) * histLoadRate
	requiredVehicles := float64(queue.Count) / availableCapacity
	
	suggestedCount := 0
	if requiredVehicles > 1.5 {
		suggestedCount = int(requiredVehicles)
	} else if requiredVehicles > 1.0 {
		suggestedCount = 1
	}
	
	reason := fmt.Sprintf("当前排队%d人, 车辆容量%d, 发车间隔%d分钟, 历史满载率%.0f%%", 
		queue.Count, avgCapacity, interval, histLoadRate*100)
	
	urgency := "low"
	if queue.Count > avgCapacity*2 {
		urgency = "high"
	} else if queue.Count > avgCapacity {
		urgency = "medium"
	}
	
	return &schemas.AdditionalVehicleSuggestionResponse{
		RouteID:        dto.RouteID,
		StationID:      dto.StationID,
		SuggestedCount: suggestedCount,
		Reason:         reason,
		Urgency:        urgency,
	}, nil
}

func (s *AdditionalVehicleService) CreateTemporaryVehicle(dto schemas.TemporaryVehicleCreateDTO, operator string) (*models.TemporaryVehicle, error) {
	existing, _ := s.tempVehicleRepo.GetByCode(dto.Code)
	if existing != nil {
		return nil, errors.New("temporary vehicle code already exists")
	}
	
	vehicle := models.TemporaryVehicle{
		Code:          dto.Code,
		RouteID:       dto.RouteID,
		StationID:     dto.StationID,
		VehicleID:     dto.VehicleID,
		DepartureTime: dto.DepartureTime,
		Capacity:      dto.Capacity,
		Status:        "pending",
		Responsible:  dto.Responsible,
		BatchID:       dto.BatchID,
		Remarks:       dto.Remarks,
	}
	
	if err := s.tempVehicleRepo.Create(&vehicle); err != nil {
		return nil, err
	}
	
	return &vehicle, nil
}

func (s *AdditionalVehicleService) ListTemporaryVehicles(page, pageSize int) ([]models.TemporaryVehicle, int64, error) {
	return s.tempVehicleRepo.List(page, pageSize)
}

func (s *AdditionalVehicleService) UpdateTemporaryVehicle(id uint, dto schemas.TemporaryVehicleUpdateDTO) (*models.TemporaryVehicle, error) {
	vehicle, err := s.tempVehicleRepo.GetByID(id)
	if err != nil {
		return nil, err
	}
	
	if dto.RouteID > 0 {
		vehicle.RouteID = dto.RouteID
	}
	if dto.StationID > 0 {
		vehicle.StationID = dto.StationID
	}
	if dto.VehicleID > 0 {
		vehicle.VehicleID = dto.VehicleID
	}
	if dto.DepartureTime != "" {
		vehicle.DepartureTime = dto.DepartureTime
	}
	if dto.Capacity > 0 {
		vehicle.Capacity = dto.Capacity
	}
	if dto.Status != "" {
		vehicle.Status = dto.Status
	}
	if dto.Responsible != "" {
		vehicle.Responsible = dto.Responsible
	}
	if dto.BatchID > 0 {
		vehicle.BatchID = dto.BatchID
	}
	if dto.Remarks != "" {
		vehicle.Remarks = dto.Remarks
	}
	
	if err := s.tempVehicleRepo.Update(vehicle); err != nil {
		return nil, err
	}
	
	return vehicle, nil
}

type QueueCapacityCheckService struct {
	queueRepo     *repositories.QueueCountRepository
	stationRepo   *repositories.WaitingStationRepository
	vehicleRepo   *repositories.VehicleCapacityRepository
	exceptionRepo *repositories.ExceptionEventRepository
}

func NewQueueCapacityCheckService(
	queueRepo *repositories.QueueCountRepository,
	stationRepo *repositories.WaitingStationRepository,
	vehicleRepo *repositories.VehicleCapacityRepository,
	exceptionRepo *repositories.ExceptionEventRepository,
) *QueueCapacityCheckService {
	return &QueueCapacityCheckService{
		queueRepo:     queueRepo,
		stationRepo:   stationRepo,
		vehicleRepo:   vehicleRepo,
		exceptionRepo: exceptionRepo,
	}
}

func (s *QueueCapacityCheckService) CheckCapacity(dto schemas.QueueCapacityCheckDTO) (*schemas.QueueCapacityCheckResponse, error) {
	queue, err := s.queueRepo.GetLatestByStationID(dto.StationID)
	if err != nil {
		return &schemas.QueueCapacityCheckResponse{
			StationID:       dto.StationID,
			CurrentQueue:    0,
			Capacity:        dto.Capacity,
			IsOverCapacity:  false,
			ExcessCount:     0,
		}, nil
	}
	
	isOverCapacity := queue.Count > dto.Capacity
	excessCount := 0
	if isOverCapacity {
		excessCount = queue.Count - dto.Capacity
	}
	
	response := &schemas.QueueCapacityCheckResponse{
		StationID:      dto.StationID,
		CurrentQueue:    queue.Count,
		Capacity:        dto.Capacity,
		IsOverCapacity:  isOverCapacity,
		ExcessCount:     excessCount,
	}
	
	if isOverCapacity {
		thresholdStr := fmt.Sprintf("%d", dto.Capacity)
		actualStr := fmt.Sprintf("%d", queue.Count)
		
		exception := models.ExceptionEvent{
			ExceptionType: "QUEUE_OVER_CAPACITY",
			EntityType:    "waiting_station",
			EntityID:      dto.StationID,
			TriggerField:  "count",
			Threshold:     thresholdStr,
			ActualValue:   actualStr,
			Status:        "pending",
			HandleLimit:   time.Now().Add(30 * time.Minute),
			BatchID:       queue.BatchID,
		}
		
		if err := s.exceptionRepo.Create(&exception); err == nil {
			response.ExceptionID = &exception.ID
		}
	}
	
	return response, nil
}

func (s *QueueCapacityCheckService) ListExceptions(page, pageSize int) ([]models.ExceptionEvent, int64, error) {
	return s.exceptionRepo.List(page, pageSize)
}

func (s *QueueCapacityCheckService) ListPendingExceptions() ([]models.ExceptionEvent, error) {
	return s.exceptionRepo.ListPending()
}

func (s *QueueCapacityCheckService) HandleException(id uint, handler, result string) error {
	exception, err := s.exceptionRepo.GetByID(id)
	if err != nil {
		return err
	}
	
	exception.Status = "handled"
	exception.Handler = handler
	exception.HandleResult = result
	
	return s.exceptionRepo.Update(exception)
}

type StatisticsService struct {
	queueRepo      *repositories.QueueCountRepository
	stationRepo    *repositories.WaitingStationRepository
	tempVehicleRepo *repositories.TemporaryVehicleRepository
	auditRepo      *repositories.AuditLogRepository
}

func NewStatisticsService(
	queueRepo *repositories.QueueCountRepository,
	stationRepo *repositories.WaitingStationRepository,
	tempVehicleRepo *repositories.TemporaryVehicleRepository,
	auditRepo *repositories.AuditLogRepository,
) *StatisticsService {
	return &StatisticsService{
		queueRepo:       queueRepo,
		stationRepo:     stationRepo,
		tempVehicleRepo: tempVehicleRepo,
		auditRepo:       auditRepo,
	}
}

func (s *StatisticsService) GetAverageWaitingTime(dto schemas.WaitingTimeStatDTO) ([]schemas.WaitingTimeStatResponse, error) {
	startDate, err := time.Parse("2006-01-02", dto.StartDate)
	if err != nil {
		return nil, errors.New("invalid start date format")
	}
	endDate, err := time.Parse("2006-01-02", dto.EndDate)
	if err != nil {
		return nil, errors.New("invalid end date format")
	}
	endDate = endDate.Add(24 * time.Hour)
	
	queues, err := s.queueRepo.GetByDateRange(startDate, endDate, dto.RouteID, dto.BatchID)
	if err != nil {
		return nil, err
	}
	
	waitTimeMap := make(map[string]*schemas.WaitingTimeStatResponse)
	
	for _, queue := range queues {
		dateKey := queue.RecordedAt.Format("2006-01-02")
		station, _ := s.stationRepo.GetByID(queue.StationID)
		
		key := dateKey
		if dto.Role != "" {
			key = dateKey + "_" + dto.Role
		}
		
		if _, ok := waitTimeMap[key]; !ok {
			waitTimeMap[key] = &schemas.WaitingTimeStatResponse{
				Date:         dateKey,
				AvgWaitTime:  0,
				TotalRecords: 0,
			}
			if dto.Role != "" {
				waitTimeMap[key].Role = dto.Role
			}
		}
		
		estimatedWaitTime := float64(queue.Count) * 2.5
		waitTimeMap[key].AvgWaitTime = (waitTimeMap[key].AvgWaitTime*float64(waitTimeMap[key].TotalRecords) + estimatedWaitTime) / float64(waitTimeMap[key].TotalRecords+1)
		waitTimeMap[key].TotalRecords++
		
		if station != nil && dto.Role == "" {
			waitTimeMap[key].RouteID = &station.RouteID
			waitTimeMap[key].BatchID = &queue.BatchID
		}
	}
	
	results := make([]schemas.WaitingTimeStatResponse, 0, len(waitTimeMap))
	for _, v := range waitTimeMap {
		results = append(results, *v)
	}
	
	return results, nil
}

func (s *StatisticsService) GetLoadRate(dto schemas.LoadRateStatDTO) ([]schemas.LoadRateStatResponse, error) {
	startDate, err := time.Parse("2006-01-02", dto.StartDate)
	if err != nil {
		return nil, errors.New("invalid start date format")
	}
	endDate, err := time.Parse("2006-01-02", dto.EndDate)
	if err != nil {
		return nil, errors.New("invalid end date format")
	}
	endDate = endDate.Add(24 * time.Hour)
	
	tempVehicles, err := s.tempVehicleRepo.List(1, 10000)
	if err != nil {
		return nil, err
	}
	
	loadRateMap := make(map[string]*schemas.LoadRateStatResponse)
	
	for _, vehicle := range tempVehicles {
		if vehicle.Status != "completed" {
			continue
		}
		
		dateKey := vehicle.CreatedAt.Format("2006-01-02")
		
		key := dateKey
		if dto.RouteID > 0 {
			key = dateKey + "_route_" + fmt.Sprintf("%d", dto.RouteID)
		}
		
		if _, ok := loadRateMap[key]; !ok {
			loadRateMap[key] = &schemas.LoadRateStatResponse{
				Date:         dateKey,
				AvgLoadRate:  0,
				TotalRecords: 0,
			}
			if dto.RouteID > 0 {
				loadRateMap[key].RouteID = &dto.RouteID
			}
		}
		
		loadRate := 0.75
		if vehicle.Capacity > 0 {
			loadRate = 0.85
		}
		
		loadRateMap[key].AvgLoadRate = (loadRateMap[key].AvgLoadRate*float64(loadRateMap[key].TotalRecords) + loadRate) / float64(loadRateMap[key].TotalRecords+1)
		loadRateMap[key].TotalRecords++
	}
	
	results := make([]schemas.LoadRateStatResponse, 0, len(loadRateMap))
	for _, v := range loadRateMap {
		results = append(results, *v)
	}
	
	return results, nil
}

type QueueSnapshotService struct {
	queueRepo    *repositories.QueueCountRepository
	snapshotRepo *repositories.QueueSnapshotRepository
	stationRepo  *repositories.WaitingStationRepository
}

func NewQueueSnapshotService(
	queueRepo *repositories.QueueCountRepository,
	snapshotRepo *repositories.QueueSnapshotRepository,
	stationRepo *repositories.WaitingStationRepository,
) *QueueSnapshotService {
	return &QueueSnapshotService{
		queueRepo:    queueRepo,
		snapshotRepo: snapshotRepo,
		stationRepo:  stationRepo,
	}
}

func (s *QueueSnapshotService) CreateSnapshot(stationID, batchID uint) (*models.QueueSnapshot, error) {
	queue, err := s.queueRepo.GetLatestByStationID(stationID)
	if err != nil {
		return nil, errors.New("no queue data for this station")
	}
	
	snapshot := models.QueueSnapshot{
		StationID:    stationID,
		QueueCount:   queue.Count,
		SnapshotTime: time.Now(),
		BatchID:      batchID,
	}
	
	if err := s.snapshotRepo.Create(&snapshot); err != nil {
		return nil, err
	}
	
	return &snapshot, nil
}

func (s *QueueSnapshotService) ListSnapshots(page, pageSize int) ([]models.QueueSnapshot, int64, error) {
	return s.snapshotRepo.List(page, pageSize)
}

func (s *QueueSnapshotService) ListSnapshotsByStation(stationID uint) ([]models.QueueSnapshot, error) {
	return s.snapshotRepo.ListByStationID(stationID)
}

func (s *QueueSnapshotService) ListSnapshotsByDateRange(startDate, endDate string) ([]models.QueueSnapshot, error) {
	start, err := time.Parse("2006-01-02", startDate)
	if err != nil {
		return nil, errors.New("invalid start date format")
	}
	end, err := time.Parse("2006-01-02", endDate)
	if err != nil {
		return nil, errors.New("invalid end date format")
	}
	end = end.Add(24 * time.Hour)
	
	return s.snapshotRepo.ListByDateRange(start, end)
}

type StatusTransitionService struct {
	transitionRepo *repositories.StatusTransitionRepository
	routeRepo      *repositories.ShuttleRouteRepository
	stationRepo    *repositories.WaitingStationRepository
	auditRepo      *repositories.AuditLogRepository
}

func NewStatusTransitionService(
	transitionRepo *repositories.StatusTransitionRepository,
	routeRepo *repositories.ShuttleRouteRepository,
	stationRepo *repositories.WaitingStationRepository,
	auditRepo *repositories.AuditLogRepository,
) *StatusTransitionService {
	return &StatusTransitionService{
		transitionRepo: transitionRepo,
		routeRepo:      routeRepo,
		stationRepo:    stationRepo,
		auditRepo:      auditRepo,
	}
}

var validTransitions = map[string][]string{
	"draft":        {"pending_review", "confirmed"},
	"pending_review": {"draft", "pending_supplement", "confirmed"},
	"pending_supplement": {"pending_review", "draft"},
	"confirmed":    {"archived"},
	"archived":      {},
	"rejected":     {},
}

func (s *StatusTransitionService) TransitionStatus(req schemas.StatusTransitionRequest) error {
	if !s.IsValidTransition(req.EntityType, req.EntityID, req.ToStatus) {
		return errors.New("invalid status transition")
	}
	
	if req.ToStatus == "rejected" && req.Reason == "" {
		return errors.New("rejection reason is required")
	}
	
	currentStatus, err := s.GetCurrentStatus(req.EntityType, req.EntityID)
	if err != nil {
		return err
	}
	
	transition := models.StatusTransition{
		EntityType: req.EntityType,
		EntityID:   req.EntityID,
		FromStatus: currentStatus,
		ToStatus:   req.ToStatus,
		Operator:   req.Operator,
		Reason:     req.Reason,
		BatchID:    req.BatchID,
	}
	
	if err := s.transitionRepo.Create(&transition); err != nil {
		return err
	}
	
	s.auditRepo.Create(&models.AuditLog{
		EntityType: req.EntityType,
		EntityID:   req.EntityID,
		Action:     "status_change",
		Operator:   req.Operator,
		OldValue:   currentStatus,
		NewValue:   req.ToStatus,
	})
	
	return s.UpdateEntityStatus(req.EntityType, req.EntityID, req.ToStatus)
}

func (s *StatusTransitionService) IsValidTransition(entityType string, entityID uint, toStatus string) bool {
	currentStatus, err := s.GetCurrentStatus(entityType, entityID)
	if err != nil {
		return false
	}
	
	validNextStatuses, exists := validTransitions[currentStatus]
	if !exists {
		return false
	}
	
	for _, status := range validNextStatuses {
		if status == toStatus {
			return true
		}
	}
	
	return false
}

func (s *StatusTransitionService) GetCurrentStatus(entityType string, entityID uint) (string, error) {
	switch entityType {
	case "shuttle_route":
		entity, err := s.routeRepo.GetByID(entityID)
		if err != nil {
			return "", err
		}
		return entity.Status, nil
	case "waiting_station":
		entity, err := s.stationRepo.GetByID(entityID)
		if err != nil {
			return "", err
		}
		return entity.Status, nil
	default:
		return "draft", nil
	}
}

func (s *StatusTransitionService) UpdateEntityStatus(entityType string, entityID uint, status string) error {
	switch entityType {
	case "shuttle_route":
		entity, err := s.routeRepo.GetByID(entityID)
		if err != nil {
			return err
		}
		entity.Status = status
		return s.routeRepo.Update(entity)
	case "waiting_station":
		entity, err := s.stationRepo.GetByID(entityID)
		if err != nil {
			return err
		}
		entity.Status = status
		return s.stationRepo.Update(entity)
	default:
		return errors.New("unknown entity type")
	}
}

func (s *StatusTransitionService) GetTransitionHistory(entityType string, entityID uint) ([]models.StatusTransition, error) {
	return s.transitionRepo.GetByEntity(entityType, entityID)
}

type AuditLogService struct {
	auditRepo *repositories.AuditLogRepository
}

func NewAuditLogService(auditRepo *repositories.AuditLogRepository) *AuditLogService {
	return &AuditLogService{auditRepo: auditRepo}
}

func (s *AuditLogService) ListLogs(page, pageSize int) ([]models.AuditLog, int64, error) {
	return s.auditRepo.List(page, pageSize)
}

func (s *AuditLogService) GetLogsByEntity(entityType string, entityID uint) ([]models.AuditLog, error) {
	return s.auditRepo.ListByEntity(entityType, entityID)
}

func (s *AuditLogService) GetLogsByBatchID(batchID uint) ([]models.AuditLog, error) {
	return s.auditRepo.ListByBatchID(batchID)
}

func (s *AuditLogService) GetLogsByDateRange(startDate, endDate string) ([]models.AuditLog, error) {
	start, err := time.Parse("2006-01-02", startDate)
	if err != nil {
		return nil, errors.New("invalid start date format")
	}
	end, err := time.Parse("2006-01-02", endDate)
	if err != nil {
		return nil, errors.New("invalid end date format")
	}
	end = end.Add(24 * time.Hour)
	
	return s.auditRepo.ListByDateRange(start, end)
}

func (s *AuditLogService) CreateLog(entityType string, entityID uint, action, operator, oldValue, newValue string, batchID uint) error {
	log := models.AuditLog{
		EntityType: entityType,
		EntityID:   entityID,
		Action:     action,
		Operator:   operator,
		OldValue:   oldValue,
		NewValue:   newValue,
		BatchID:    batchID,
	}
	
	return s.auditRepo.Create(&log)
}

type VehicleCapacityService struct {
	vehicleRepo *repositories.VehicleCapacityRepository
	auditRepo   *repositories.AuditLogRepository
}

func NewVehicleCapacityService(vehicleRepo *repositories.VehicleCapacityRepository, auditRepo *repositories.AuditLogRepository) *VehicleCapacityService {
	return &VehicleCapacityService{
		vehicleRepo: vehicleRepo,
		auditRepo:   auditRepo,
	}
}

func (s *VehicleCapacityService) CreateVehicleCapacity(dto schemas.VehicleCapacityCreateDTO, operator string) (*models.VehicleCapacity, error) {
	existing, _ := s.vehicleRepo.GetByCode(dto.Code)
	if existing != nil {
		return nil, errors.New("vehicle capacity code already exists")
	}
	
	vehicle := models.VehicleCapacity{
		Code:        dto.Code,
		VehicleType: dto.VehicleType,
		Capacity:    dto.Capacity,
		Status:      "active",
		Responsible: dto.Responsible,
		BatchID:     dto.BatchID,
		Remarks:     dto.Remarks,
	}
	
	if err := s.vehicleRepo.Create(&vehicle); err != nil {
		return nil, err
	}
	
	s.auditRepo.Create(&models.AuditLog{
		EntityType: "vehicle_capacity",
		EntityID:   vehicle.ID,
		Action:     "create",
		Operator:   operator,
		NewValue:   fmt.Sprintf("Code: %s, Type: %s, Capacity: %d", vehicle.Code, vehicle.VehicleType, vehicle.Capacity),
	})
	
	return &vehicle, nil
}

func (s *VehicleCapacityService) GetVehicleCapacity(id uint) (*models.VehicleCapacity, error) {
	return s.vehicleRepo.GetByID(id)
}

func (s *VehicleCapacityService) ListVehicleCapacities(page, pageSize int) ([]models.VehicleCapacity, int64, error) {
	return s.vehicleRepo.List(page, pageSize)
}

func (s *VehicleCapacityService) UpdateVehicleCapacity(id uint, dto schemas.VehicleCapacityUpdateDTO, operator string) (*models.VehicleCapacity, error) {
	vehicle, err := s.vehicleRepo.GetByID(id)
	if err != nil {
		return nil, err
	}
	
	oldValue, _ := json.Marshal(vehicle)
	
	if dto.VehicleType != "" {
		vehicle.VehicleType = dto.VehicleType
	}
	if dto.Capacity > 0 {
		vehicle.Capacity = dto.Capacity
	}
	if dto.Status != "" {
		vehicle.Status = dto.Status
	}
	if dto.Responsible != "" {
		vehicle.Responsible = dto.Responsible
	}
	if dto.BatchID > 0 {
		vehicle.BatchID = dto.BatchID
	}
	if dto.Remarks != "" {
		vehicle.Remarks = dto.Remarks
	}
	
	if err := s.vehicleRepo.Update(vehicle); err != nil {
		return nil, err
	}
	
	newValue, _ := json.Marshal(vehicle)
	s.auditRepo.Create(&models.AuditLog{
		EntityType: "vehicle_capacity",
		EntityID:   vehicle.ID,
		Action:     "update",
		Operator:   operator,
		OldValue:   string(oldValue),
		NewValue:   string(newValue),
	})
	
	return vehicle, nil
}

func (s *VehicleCapacityService) DeleteVehicleCapacity(id uint, operator string) error {
	vehicle, err := s.vehicleRepo.GetByID(id)
	if err != nil {
		return err
	}
	
	s.auditRepo.Create(&models.AuditLog{
		EntityType: "vehicle_capacity",
		EntityID:   vehicle.ID,
		Action:     "delete",
		Operator:   operator,
		OldValue:   fmt.Sprintf("Code: %s, Type: %s", vehicle.Code, vehicle.VehicleType),
	})
	
	return s.vehicleRepo.Delete(id)
}

type DepartureTimeService struct {
	departureRepo *repositories.DepartureTimeRepository
	routeRepo     *repositories.ShuttleRouteRepository
	auditRepo     *repositories.AuditLogRepository
}

func NewDepartureTimeService(
	departureRepo *repositories.DepartureTimeRepository,
	routeRepo *repositories.ShuttleRouteRepository,
	auditRepo *repositories.AuditLogRepository,
) *DepartureTimeService {
	return &DepartureTimeService{
		departureRepo: departureRepo,
		routeRepo:     routeRepo,
		auditRepo:     auditRepo,
	}
}

func (s *DepartureTimeService) CreateDepartureTime(dto schemas.DepartureTimeCreateDTO, operator string) (*models.DepartureTime, error) {
	_, err := s.routeRepo.GetByID(dto.RouteID)
	if err != nil {
		return nil, errors.New("route not found")
	}
	
	departure := models.DepartureTime{
		RouteID:       dto.RouteID,
		DepartureTime: dto.DepartureTime,
		Sequence:      dto.Sequence,
		Status:        "active",
		Responsible:  dto.Responsible,
		BatchID:       dto.BatchID,
		Remarks:       dto.Remarks,
	}
	
	if err := s.departureRepo.Create(&departure); err != nil {
		return nil, err
	}
	
	s.auditRepo.Create(&models.AuditLog{
		EntityType: "departure_time",
		EntityID:   departure.ID,
		Action:     "create",
		Operator:   operator,
		NewValue:   fmt.Sprintf("RouteID: %d, Time: %s", departure.RouteID, departure.DepartureTime),
	})
	
	return &departure, nil
}

func (s *DepartureTimeService) GetDepartureTime(id uint) (*models.DepartureTime, error) {
	return s.departureRepo.GetByID(id)
}

func (s *DepartureTimeService) ListDepartureTimes(page, pageSize int) ([]models.DepartureTime, int64, error) {
	return s.departureRepo.List(page, pageSize)
}

func (s *DepartureTimeService) ListDepartureTimesByRoute(routeID uint) ([]models.DepartureTime, error) {
	return s.departureRepo.ListByRouteID(routeID)
}

func (s *DepartureTimeService) UpdateDepartureTime(id uint, dto schemas.DepartureTimeUpdateDTO, operator string) (*models.DepartureTime, error) {
	departure, err := s.departureRepo.GetByID(id)
	if err != nil {
		return nil, err
	}
	
	if dto.DepartureTime != "" {
		departure.DepartureTime = dto.DepartureTime
	}
	if dto.Sequence > 0 {
		departure.Sequence = dto.Sequence
	}
	if dto.Status != "" {
		departure.Status = dto.Status
	}
	if dto.Responsible != "" {
		departure.Responsible = dto.Responsible
	}
	if dto.BatchID > 0 {
		departure.BatchID = dto.BatchID
	}
	if dto.Remarks != "" {
		departure.Remarks = dto.Remarks
	}
	
	if err := s.departureRepo.Update(departure); err != nil {
		return nil, err
	}
	
	return departure, nil
}

func (s *DepartureTimeService) DeleteDepartureTime(id uint, operator string) error {
	departure, err := s.departureRepo.GetByID(id)
	if err != nil {
		return err
	}
	
	s.auditRepo.Create(&models.AuditLog{
		EntityType: "departure_time",
		EntityID:   departure.ID,
		Action:     "delete",
		Operator:   operator,
		OldValue:   fmt.Sprintf("RouteID: %d, Time: %s", departure.RouteID, departure.DepartureTime),
	})
	
	return s.departureRepo.Delete(id)
}

type QueueCountService struct {
	queueRepo  *repositories.QueueCountRepository
	stationRepo *repositories.WaitingStationRepository
	auditRepo   *repositories.AuditLogRepository
}

func NewQueueCountService(
	queueRepo *repositories.QueueCountRepository,
	stationRepo *repositories.WaitingStationRepository,
	auditRepo *repositories.AuditLogRepository,
) *QueueCountService {
	return &QueueCountService{
		queueRepo:  queueRepo,
		stationRepo: stationRepo,
		auditRepo:   auditRepo,
	}
}

func (s *QueueCountService) CreateQueueCount(dto schemas.QueueCountCreateDTO, operator string) (*models.QueueCount, error) {
	_, err := s.stationRepo.GetByID(dto.StationID)
	if err != nil {
		return nil, errors.New("station not found")
	}
	
	queue := models.QueueCount{
		StationID:   dto.StationID,
		Count:       dto.Count,
		RecordedAt:  time.Now(),
		Status:      "recorded",
		Responsible: dto.Responsible,
		BatchID:     dto.BatchID,
		Remarks:     dto.Remarks,
	}
	
	if !dto.RecordedAt.IsZero() {
		queue.RecordedAt = dto.RecordedAt
	}
	
	if err := s.queueRepo.Create(&queue); err != nil {
		return nil, err
	}
	
	s.auditRepo.Create(&models.AuditLog{
		EntityType: "queue_count",
		EntityID:   queue.ID,
		Action:     "create",
		Operator:   operator,
		NewValue:   fmt.Sprintf("StationID: %d, Count: %d", queue.StationID, queue.Count),
	})
	
	return &queue, nil
}

func (s *QueueCountService) GetQueueCount(id uint) (*models.QueueCount, error) {
	return s.queueRepo.GetByID(id)
}

func (s *QueueCountService) ListQueueCounts(page, pageSize int) ([]models.QueueCount, int64, error) {
	return s.queueRepo.List(page, pageSize)
}

func (s *QueueCountService) GetQueueCountsByStation(stationID uint) ([]models.QueueCount, error) {
	return s.queueRepo.GetByStationID(stationID)
}

func (s *QueueCountService) UpdateQueueCount(id uint, dto schemas.QueueCountUpdateDTO, operator string) (*models.QueueCount, error) {
	queue, err := s.queueRepo.GetByID(id)
	if err != nil {
		return nil, err
	}
	
	if dto.Count > 0 {
		queue.Count = dto.Count
	}
	if !dto.RecordedAt.IsZero() {
		queue.RecordedAt = dto.RecordedAt
	}
	if dto.Status != "" {
		queue.Status = dto.Status
	}
	if dto.Responsible != "" {
		queue.Responsible = dto.Responsible
	}
	if dto.BatchID > 0 {
		queue.BatchID = dto.BatchID
	}
	if dto.Remarks != "" {
		queue.Remarks = dto.Remarks
	}
	
	if err := s.queueRepo.Update(queue); err != nil {
		return nil, err
	}
	
	return queue, nil
}

func (s *QueueCountService) DeleteQueueCount(id uint, operator string) error {
	queue, err := s.queueRepo.GetByID(id)
	if err != nil {
		return err
	}
	
	s.auditRepo.Create(&models.AuditLog{
		EntityType: "queue_count",
		EntityID:   queue.ID,
		Action:     "delete",
		Operator:   operator,
		OldValue:   fmt.Sprintf("StationID: %d, Count: %d", queue.StationID, queue.Count),
	})
	
	return s.queueRepo.Delete(id)
}

type RideFeedbackService struct {
	feedbackRepo *repositories.RideFeedbackRepository
	routeRepo    *repositories.ShuttleRouteRepository
	stationRepo  *repositories.WaitingStationRepository
	auditRepo    *repositories.AuditLogRepository
}

func NewRideFeedbackService(
	feedbackRepo *repositories.RideFeedbackRepository,
	routeRepo *repositories.ShuttleRouteRepository,
	stationRepo *repositories.WaitingStationRepository,
	auditRepo *repositories.AuditLogRepository,
) *RideFeedbackService {
	return &RideFeedbackService{
		feedbackRepo: feedbackRepo,
		routeRepo:    routeRepo,
		stationRepo:  stationRepo,
		auditRepo:    auditRepo,
	}
}

func (s *RideFeedbackService) CreateRideFeedback(dto schemas.RideFeedbackCreateDTO, operator string) (*models.RideFeedback, error) {
	feedback := models.RideFeedback{
		RouteID:      dto.RouteID,
		StationID:    dto.StationID,
		FeedbackType: dto.FeedbackType,
		Content:      dto.Content,
		Status:       "pending",
		Responsible:  dto.Responsible,
		BatchID:      dto.BatchID,
		Remarks:      dto.Remarks,
	}
	
	if err := s.feedbackRepo.Create(&feedback); err != nil {
		return nil, err
	}
	
	s.auditRepo.Create(&models.AuditLog{
		EntityType: "ride_feedback",
		EntityID:   feedback.ID,
		Action:     "create",
		Operator:   operator,
		NewValue:   fmt.Sprintf("Type: %s, Content: %s", feedback.FeedbackType, feedback.Content),
	})
	
	return &feedback, nil
}

func (s *RideFeedbackService) GetRideFeedback(id uint) (*models.RideFeedback, error) {
	return s.feedbackRepo.GetByID(id)
}

func (s *RideFeedbackService) ListRideFeedbacks(page, pageSize int) ([]models.RideFeedback, int64, error) {
	return s.feedbackRepo.List(page, pageSize)
}

func (s *RideFeedbackService) UpdateRideFeedback(id uint, dto schemas.RideFeedbackUpdateDTO, operator string) (*models.RideFeedback, error) {
	feedback, err := s.feedbackRepo.GetByID(id)
	if err != nil {
		return nil, err
	}
	
	if dto.Content != "" {
		feedback.Content = dto.Content
	}
	if dto.Status != "" {
		feedback.Status = dto.Status
	}
	if dto.Responsible != "" {
		feedback.Responsible = dto.Responsible
	}
	if dto.Remarks != "" {
		feedback.Remarks = dto.Remarks
	}
	
	if err := s.feedbackRepo.Update(feedback); err != nil {
		return nil, err
	}
	
	return feedback, nil
}

func (s *RideFeedbackService) DeleteRideFeedback(id uint, operator string) error {
	feedback, err := s.feedbackRepo.GetByID(id)
	if err != nil {
		return err
	}
	
	s.auditRepo.Create(&models.AuditLog{
		EntityType: "ride_feedback",
		EntityID:   feedback.ID,
		Action:     "delete",
		Operator:   operator,
		OldValue:   fmt.Sprintf("Type: %s", feedback.FeedbackType),
	})
	
	return s.feedbackRepo.Delete(id)
}

type RuleConfigService struct {
	ruleRepo *repositories.RuleConfigRepository
	auditRepo *repositories.AuditLogRepository
}

func NewRuleConfigService(ruleRepo *repositories.RuleConfigRepository, auditRepo *repositories.AuditLogRepository) *RuleConfigService {
	return &RuleConfigService{
		ruleRepo:  ruleRepo,
		auditRepo: auditRepo,
	}
}

func (s *RuleConfigService) CreateRuleConfig(dto schemas.RuleConfigCreateDTO, operator string) (*models.RuleConfig, error) {
	existing, _ := s.ruleRepo.GetByCode(dto.RuleCode)
	if existing != nil {
		return nil, errors.New("rule code already exists")
	}
	
	rule := models.RuleConfig{
		RuleCode:    dto.RuleCode,
		RuleName:    dto.RuleName,
		RuleType:    dto.RuleType,
		RuleValue:   dto.RuleValue,
		Status:      "active",
		Responsible: dto.Responsible,
		BatchID:     dto.BatchID,
		Remarks:     dto.Remarks,
	}
	
	if err := s.ruleRepo.Create(&rule); err != nil {
		return nil, err
	}
	
	s.auditRepo.Create(&models.AuditLog{
		EntityType: "rule_config",
		EntityID:   rule.ID,
		Action:     "create",
		Operator:   operator,
		NewValue:   fmt.Sprintf("Code: %s, Name: %s, Value: %s", rule.RuleCode, rule.RuleName, rule.RuleValue),
	})
	
	return &rule, nil
}

func (s *RuleConfigService) GetRuleConfig(id uint) (*models.RuleConfig, error) {
	return s.ruleRepo.GetByID(id)
}

func (s *RuleConfigService) ListRuleConfigs(page, pageSize int) ([]models.RuleConfig, int64, error) {
	return s.ruleRepo.List(page, pageSize)
}

func (s *RuleConfigService) GetActiveRules() ([]models.RuleConfig, error) {
	return s.ruleRepo.GetActiveRules()
}

func (s *RuleConfigService) UpdateRuleConfig(id uint, dto schemas.RuleConfigUpdateDTO, operator string) (*models.RuleConfig, error) {
	rule, err := s.ruleRepo.GetByID(id)
	if err != nil {
		return nil, err
	}
	
	if dto.RuleName != "" {
		rule.RuleName = dto.RuleName
	}
	if dto.RuleType != "" {
		rule.RuleType = dto.RuleType
	}
	if dto.RuleValue != "" {
		rule.RuleValue = dto.RuleValue
	}
	if dto.Status != "" {
		rule.Status = dto.Status
	}
	if dto.Responsible != "" {
		rule.Responsible = dto.Responsible
	}
	if dto.Remarks != "" {
		rule.Remarks = dto.Remarks
	}
	
	if err := s.ruleRepo.Update(rule); err != nil {
		return nil, err
	}
	
	return rule, nil
}

func (s *RuleConfigService) DeleteRuleConfig(id uint, operator string) error {
	rule, err := s.ruleRepo.GetByID(id)
	if err != nil {
		return err
	}
	
	s.auditRepo.Create(&models.AuditLog{
		EntityType: "rule_config",
		EntityID:   rule.ID,
		Action:     "delete",
		Operator:   operator,
		OldValue:   fmt.Sprintf("Code: %s, Name: %s", rule.RuleCode, rule.RuleName),
	})
	
	return s.ruleRepo.Delete(id)
}
