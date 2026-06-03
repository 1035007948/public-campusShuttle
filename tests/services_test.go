package services_test

import (
	"testing"
	"shuttle-bus-management/src/models"
	"shuttle-bus-management/src/repositories"
	"shuttle-bus-management/src/services"
	"shuttle-bus-management/src/schemas"
	"shuttle-bus-management/src/database"
	"os"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func setupTestDB(t *testing.T) {
	dbPath := "./data/test_shuttle.db"
	os.MkdirAll("./data", 0755)
	
	err := database.InitDB(dbPath)
	require.NoError(t, err)
}

func TestShuttleRouteCRUD(t *testing.T) {
	setupTestDB(t)
	db := database.GetDB()
	
	routeRepo := repositories.NewShuttleRouteRepository(db)
	stationRepo := repositories.NewWaitingStationRepository(db)
	queueRepo := repositories.NewQueueCountRepository(db)
	auditRepo := repositories.NewAuditLogRepository(db)
	transitionRepo := repositories.NewStatusTransitionRepository(db)
	
	routeService := services.NewShuttleRouteService(routeRepo, stationRepo, queueRepo, auditRepo, transitionRepo)
	
	dto := schemas.ShuttleRouteCreateDTO{
		Code:        "TEST001",
		Name:        "测试线路",
		Status:      "draft",
		Responsible: "测试人",
		StartTime:   "08:00",
		EndTime:     "18:00",
	}
	
	route, err := routeService.CreateRoute(dto, "tester")
	assert.NoError(t, err)
	assert.Equal(t, "TEST001", route.Code)
	assert.Equal(t, "测试线路", route.Name)
	
	route, err = routeService.GetRoute(route.ID)
	assert.NoError(t, err)
	assert.NotNil(t, route)
	
	routes, total, err := routeService.ListRoutes(1, 10)
	assert.NoError(t, err)
	assert.Greater(t, total, int64(0))
	assert.Greater(t, len(routes), 0)
	
	updateDTO := schemas.ShuttleRouteUpdateDTO{
		Name:   "更新线路",
		Status: "confirmed",
	}
	
	route, err = routeService.UpdateRoute(route.ID, updateDTO, "tester")
	assert.NoError(t, err)
	assert.Equal(t, "更新线路", route.Name)
	
	err = routeService.DeleteRoute(route.ID, "tester")
	assert.NoError(t, err)
}

func TestWaitingStationCRUD(t *testing.T) {
	setupTestDB(t)
	db := database.GetDB()
	
	routeRepo := repositories.NewShuttleRouteRepository(db)
	stationRepo := repositories.NewWaitingStationRepository(db)
	queueRepo := repositories.NewQueueCountRepository(db)
	auditRepo := repositories.NewAuditLogRepository(db)
	transitionRepo := repositories.NewStatusTransitionRepository(db)
	
	routeService := services.NewShuttleRouteService(routeRepo, stationRepo, queueRepo, auditRepo, transitionRepo)
	stationService := services.NewWaitingStationService(stationRepo, routeRepo, queueRepo, auditRepo, transitionRepo)
	
	routeDTO := schemas.ShuttleRouteCreateDTO{
		Code: "ROUTE001",
		Name: "测试线路",
	}
	route, _ := routeService.CreateRoute(routeDTO, "tester")
	
	stationDTO := schemas.WaitingStationCreateDTO{
		Code:    "ST001",
		Name:    "测试站点",
		RouteID: route.ID,
		Status:  "draft",
	}
	
	station, err := stationService.CreateStation(stationDTO, "tester")
	assert.NoError(t, err)
	assert.Equal(t, "ST001", station.Code)
	
	station, err = stationService.GetStation(station.ID)
	assert.NoError(t, err)
	assert.NotNil(t, station)
	
	stations, total, err := stationService.ListStations(1, 10)
	assert.NoError(t, err)
	assert.Greater(t, total, int64(0))
}

func TestStatusTransition(t *testing.T) {
	setupTestDB(t)
	db := database.GetDB()
	
	routeRepo := repositories.NewShuttleRouteRepository(db)
	stationRepo := repositories.NewWaitingStationRepository(db)
	queueRepo := repositories.NewQueueCountRepository(db)
	auditRepo := repositories.NewAuditLogRepository(db)
	transitionRepo := repositories.NewStatusTransitionRepository(db)
	
	routeService := services.NewShuttleRouteService(routeRepo, stationRepo, queueRepo, auditRepo, transitionRepo)
	transitionService := services.NewStatusTransitionService(transitionRepo, routeRepo, stationRepo, auditRepo)
	
	routeDTO := schemas.ShuttleRouteCreateDTO{
		Code: "ROUTE002",
		Name: "测试线路2",
	}
	route, _ := routeService.CreateRoute(routeDTO, "tester")
	
	transitionReq := schemas.StatusTransitionRequest{
		EntityType: "shuttle_route",
		EntityID:   route.ID,
		ToStatus:   "confirmed",
		Operator:   "tester",
		Reason:     "审核通过",
	}
	
	err := transitionService.TransitionStatus(transitionReq)
	assert.NoError(t, err)
	
	route, _ = routeService.GetRoute(route.ID)
	assert.Equal(t, "confirmed", route.Status)
}

func TestQueuePrediction(t *testing.T) {
	setupTestDB(t)
	db := database.GetDB()
	
	routeRepo := repositories.NewShuttleRouteRepository(db)
	stationRepo := repositories.NewWaitingStationRepository(db)
	queueRepo := services.NewQueueCountService(repositories.NewQueueCountRepository(db), stationRepo, repositories.NewAuditLogRepository(db))
	queueRepo2 := repositories.NewQueueCountRepository(db)
	
	routeService := services.NewShuttleRouteService(routeRepo, stationRepo, queueRepo2, repositories.NewAuditLogRepository(db), repositories.NewStatusTransitionRepository(db))
	queuePredictionService := services.NewQueuePredictionService(stationRepo, queueRepo2, routeRepo)
	
	routeDTO := schemas.ShuttleRouteCreateDTO{
		Code:   "ROUTE003",
		Name:   "测试线路3",
		Status: "confirmed",
	}
	route, _ := routeService.CreateRoute(routeDTO, "tester")
	
	stationDTO := schemas.WaitingStationCreateDTO{
		Code:    "ST002",
		Name:    "测试站点2",
		RouteID: route.ID,
	}
	station, _ := services.NewWaitingStationService(stationRepo, routeRepo, queueRepo2, repositories.NewAuditLogRepository(db), repositories.NewStatusTransitionRepository(db)).CreateStation(stationDTO, "tester")
	
	queueDTO := schemas.QueueCountCreateDTO{
		StationID: station.ID,
		Count:     25,
	}
	queueRepo.CreateQueueCount(queueDTO, "tester")
	
	prediction, err := queuePredictionService.PredictQueue(schemas.QueuePredictionDTO{
		RouteID:    route.ID,
		StationID:  station.ID,
		TargetHour: 9,
	})
	
	assert.NoError(t, err)
	assert.NotNil(t, prediction)
	assert.GreaterOrEqual(t, prediction.PredictedCount, 0)
}

func TestAdditionalVehicleSuggestion(t *testing.T) {
	setupTestDB(t)
	db := database.GetDB()
	
	routeRepo := repositories.NewShuttleRouteRepository(db)
	stationRepo := repositories.NewWaitingStationRepository(db)
	vehicleRepo := repositories.NewVehicleCapacityRepository(db)
	queueRepo := repositories.NewQueueCountRepository(db)
	tempVehicleRepo := repositories.NewTemporaryVehicleRepository(db)
	departureRepo := repositories.NewDepartureTimeRepository(db)
	ruleRepo := repositories.NewRuleConfigRepository(db)
	exceptionRepo := repositories.NewExceptionEventRepository(db)
	
	routeService := services.NewShuttleRouteService(routeRepo, stationRepo, queueRepo, repositories.NewAuditLogRepository(db), repositories.NewStatusTransitionRepository(db))
	stationService := services.NewWaitingStationService(stationRepo, routeRepo, queueRepo, repositories.NewAuditLogRepository(db), repositories.NewStatusTransitionRepository(db))
	vehicleService := services.NewVehicleCapacityService(vehicleRepo, repositories.NewAuditLogRepository(db))
	departureService := services.NewDepartureTimeService(departureRepo, routeRepo, repositories.NewAuditLogRepository(db))
	additionalVehicleService := services.NewAdditionalVehicleService(stationRepo, queueRepo, routeRepo, vehicleRepo, tempVehicleRepo, departureRepo, ruleRepo, exceptionRepo)
	
	routeDTO := schemas.ShuttleRouteCreateDTO{
		Code:   "ROUTE004",
		Name:   "测试线路4",
		Status: "confirmed",
	}
	route, _ := routeService.CreateRoute(routeDTO, "tester")
	
	stationDTO := schemas.WaitingStationCreateDTO{
		Code:    "ST003",
		Name:    "测试站点3",
		RouteID: route.ID,
	}
	station, _ := stationService.CreateStation(stationDTO, "tester")
	
	vehicleDTO := schemas.VehicleCapacityCreateDTO{
		Code:        "VC_TEST",
		VehicleType: "大型客车",
		Capacity:    45,
		Status:      "active",
	}
	vehicleService.CreateVehicleCapacity(vehicleDTO, "tester")
	
	queueDTO := schemas.QueueCountCreateDTO{
		StationID: station.ID,
		Count:     50,
	}
	services.NewQueueCountService(queueRepo, stationRepo, repositories.NewAuditLogRepository(db)).CreateQueueCount(queueDTO, "tester")
	
	departureDTO := schemas.DepartureTimeCreateDTO{
		RouteID:       route.ID,
		DepartureTime: "08:00",
		Sequence:      1,
	}
	departureService.CreateDepartureTime(departureDTO, "tester")
	
	suggestion, err := additionalVehicleService.CalculateSuggestion(schemas.AdditionalVehicleSuggestionDTO{
		RouteID:     route.ID,
		StationID:   station.ID,
		CurrentHour: 8,
	})
	
	assert.NoError(t, err)
	assert.NotNil(t, suggestion)
}

func TestQueueCapacityCheck(t *testing.T) {
	setupTestDB(t)
	db := database.GetDB()
	
	routeRepo := repositories.NewShuttleRouteRepository(db)
	stationRepo := repositories.NewWaitingStationRepository(db)
	vehicleRepo := repositories.NewVehicleCapacityRepository(db)
	queueRepo := repositories.NewQueueCountRepository(db)
	exceptionRepo := repositories.NewExceptionEventRepository(db)
	
	routeService := services.NewShuttleRouteService(routeRepo, stationRepo, queueRepo, repositories.NewAuditLogRepository(db), repositories.NewStatusTransitionRepository(db))
	stationService := services.NewWaitingStationService(stationRepo, routeRepo, queueRepo, repositories.NewAuditLogRepository(db), repositories.NewStatusTransitionRepository(db))
	capacityCheckService := services.NewQueueCapacityCheckService(queueRepo, stationRepo, vehicleRepo, exceptionRepo)
	
	routeDTO := schemas.ShuttleRouteCreateDTO{
		Code:   "ROUTE005",
		Name:   "测试线路5",
		Status: "confirmed",
	}
	route, _ := routeService.CreateRoute(routeDTO, "tester")
	
	stationDTO := schemas.WaitingStationCreateDTO{
		Code:    "ST004",
		Name:    "测试站点4",
		RouteID: route.ID,
	}
	station, _ := stationService.CreateStation(stationDTO, "tester")
	
	queueDTO := schemas.QueueCountCreateDTO{
		StationID: station.ID,
		Count:     50,
	}
	services.NewQueueCountService(queueRepo, stationRepo, repositories.NewAuditLogRepository(db)).CreateQueueCount(queueDTO, "tester")
	
	result, err := capacityCheckService.CheckCapacity(schemas.QueueCapacityCheckDTO{
		StationID: station.ID,
		Capacity:  40,
	})
	
	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.True(t, result.IsOverCapacity)
	assert.Equal(t, 10, result.ExcessCount)
	assert.NotNil(t, result.ExceptionID)
}

func TestStationImport(t *testing.T) {
	setupTestDB(t)
	db := database.GetDB()
	
	routeRepo := repositories.NewShuttleRouteRepository(db)
	stationRepo := repositories.NewWaitingStationRepository(db)
	queueRepo := repositories.NewQueueCountRepository(db)
	auditRepo := repositories.NewAuditLogRepository(db)
	transitionRepo := repositories.NewStatusTransitionRepository(db)
	
	routeService := services.NewShuttleRouteService(routeRepo, stationRepo, queueRepo, auditRepo, transitionRepo)
	stationService := services.NewWaitingStationService(stationRepo, routeRepo, queueRepo, auditRepo, transitionRepo)
	
	routeDTO := schemas.ShuttleRouteCreateDTO{
		Code: "ROUTE006",
		Name: "测试线路6",
	}
	route, _ := routeService.CreateRoute(routeDTO, "tester")
	
	importDTOs := []schemas.StationImportDTO{
		{Code: "IMP001", Name: "导入站点1", RouteID: route.ID},
		{Code: "IMP002", Name: "导入站点2", RouteID: route.ID},
		{Code: "IMP003", Name: "导入站点3", RouteID: route.ID},
	}
	
	result := stationService.ImportStations(importDTOs, 1, "tester")
	
	assert.Equal(t, 3, result.TotalCount)
	assert.Equal(t, 3, result.ValidCount)
	assert.Equal(t, 0, result.InvalidCount)
}
