package main

import (
	"fmt"
	"shuttle-bus-management/src/database"
	"shuttle-bus-management/src/repositories"
	"shuttle-bus-management/src/services"
	"shuttle-bus-management/src/schemas"
	"shuttle-bus-management/src/models"
	"shuttle-bus-management/src/routers"
	"log"
	"os"
)

func main() {
	log.Println("=== Shuttle Bus Management System ===")
	log.Println("Starting service initialization...")
	
	dbPath := os.Getenv("DB_PATH")
	if dbPath == "" {
		dbPath = "./data/shuttle.db"
	}
	
	log.Printf("Database path: %s", dbPath)
	
	if err := database.InitDB(dbPath); err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}
	
	log.Println("Database initialized successfully")
	
	db := database.GetDB()
	
	routeRepo := repositories.NewShuttleRouteRepository(db)
	stationRepo := repositories.NewWaitingStationRepository(db)
	vehicleRepo := repositories.NewVehicleCapacityRepository(db)
	queueRepo := repositories.NewQueueCountRepository(db)
	tempVehicleRepo := repositories.NewTemporaryVehicleRepository(db)
	departureRepo := repositories.NewDepartureTimeRepository(db)
	feedbackRepo := repositories.NewRideFeedbackRepository(db)
	transitionRepo := repositories.NewStatusTransitionRepository(db)
	ruleRepo := repositories.NewRuleConfigRepository(db)
	exceptionRepo := repositories.NewExceptionEventRepository(db)
	auditRepo := repositories.NewAuditLogRepository(db)
	snapshotRepo := repositories.NewQueueSnapshotRepository(db)
	
	log.Println("Initializing services...")
	
	routeService := services.NewShuttleRouteService(routeRepo, stationRepo, queueRepo, auditRepo, transitionRepo)
	stationService := services.NewWaitingStationService(stationRepo, routeRepo, queueRepo, auditRepo, transitionRepo)
	queuePredictionService := services.NewQueuePredictionService(stationRepo, queueRepo, routeRepo)
	additionalVehicleService := services.NewAdditionalVehicleService(stationRepo, queueRepo, routeRepo, vehicleRepo, tempVehicleRepo, departureRepo, ruleRepo, exceptionRepo)
	capacityCheckService := services.NewQueueCapacityCheckService(queueRepo, stationRepo, vehicleRepo, exceptionRepo)
	statisticsService := services.NewStatisticsService(queueRepo, stationRepo, tempVehicleRepo, auditRepo)
	snapshotService := services.NewQueueSnapshotService(queueRepo, snapshotRepo, stationRepo)
	transitionService := services.NewStatusTransitionService(transitionRepo, routeRepo, stationRepo, auditRepo)
	auditLogService := services.NewAuditLogService(auditRepo)
	vehicleCapacityService := services.NewVehicleCapacityService(vehicleRepo, auditRepo)
	departureTimeService := services.NewDepartureTimeService(departureRepo, routeRepo, auditRepo)
	queueCountService := services.NewQueueCountService(queueRepo, stationRepo, auditRepo)
	rideFeedbackService := services.NewRideFeedbackService(feedbackRepo, routeRepo, stationRepo, auditRepo)
	ruleConfigService := services.NewRuleConfigService(ruleRepo, auditRepo)
	
	router := routers.NewRouter(
		routeService,
		stationService,
		queuePredictionService,
		additionalVehicleService,
		capacityCheckService,
		statisticsService,
		snapshotService,
		transitionService,
		auditLogService,
		vehicleCapacityService,
		departureTimeService,
		queueCountService,
		rideFeedbackService,
		ruleConfigService,
	)
	
	engine := router.SetupRoutes()
	
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	
	log.Printf("========================================")
	log.Printf("Server starting on http://localhost:%s", port)
	log.Printf("========================================")
	
	if err := engine.Run(":" + port); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}

func printSystemInfo() {
	fmt.Println("Shuttle Bus Management System")
	fmt.Println("Version: 1.0.0")
	fmt.Println("Go Version: 1.21+")
	fmt.Println("Database: SQLite")
	fmt.Println("Framework: Gin + Gorm")
}
