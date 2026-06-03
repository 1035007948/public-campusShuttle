package routers

import (
	"shuttle-bus-management/src/services"
	"shuttle-bus-management/src/schemas"
	"github.com/gin-gonic/gin"
	"strconv"
	"net/http"
)

type Router struct {
	engine               *gin.Engine
	routeService         *services.ShuttleRouteService
	stationService       *services.WaitingStationService
	queuePredictionSvc   *services.QueuePredictionService
	additionalVehicleSvc *services.AdditionalVehicleService
	capacityCheckSvc     *services.QueueCapacityCheckService
	statisticsSvc        *services.StatisticsService
	snapshotSvc          *services.QueueSnapshotService
	transitionSvc        *services.StatusTransitionService
	auditLogSvc          *services.AuditLogService
	vehicleCapacitySvc   *services.VehicleCapacityService
	departureTimeSvc     *services.DepartureTimeService
	queueCountSvc        *services.QueueCountService
	rideFeedbackSvc      *services.RideFeedbackService
	ruleConfigSvc        *services.RuleConfigService
}

func NewRouter(
	routeService *services.ShuttleRouteService,
	stationService *services.WaitingStationService,
	queuePredictionSvc *services.QueuePredictionService,
	additionalVehicleSvc *services.AdditionalVehicleService,
	capacityCheckSvc *services.QueueCapacityCheckService,
	statisticsSvc *services.StatisticsService,
	snapshotSvc *services.QueueSnapshotService,
	transitionSvc *services.StatusTransitionService,
	auditLogSvc *services.AuditLogService,
	vehicleCapacitySvc *services.VehicleCapacityService,
	departureTimeSvc *services.DepartureTimeService,
	queueCountSvc *services.QueueCountService,
	rideFeedbackSvc *services.RideFeedbackService,
	ruleConfigSvc *services.RuleConfigService,
) *Router {
	return &Router{
		engine:               gin.Default(),
		routeService:         routeService,
		stationService:       stationService,
		queuePredictionSvc:   queuePredictionSvc,
		additionalVehicleSvc: additionalVehicleSvc,
		capacityCheckSvc:     capacityCheckSvc,
		statisticsSvc:        statisticsSvc,
		snapshotSvc:          snapshotSvc,
		transitionSvc:       transitionSvc,
		auditLogSvc:          auditLogSvc,
		vehicleCapacitySvc:   vehicleCapacitySvc,
		departureTimeSvc:     departureTimeSvc,
		queueCountSvc:        queueCountSvc,
		rideFeedbackSvc:      rideFeedbackSvc,
		ruleConfigSvc:        ruleConfigSvc,
	}
}

func (r *Router) SetupRoutes() *gin.Engine {
	r.engine.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	routeGroup := r.engine.Group("/api/v1/routes")
	{
		routeGroup.POST("", r.createRoute)
		routeGroup.GET("", r.listRoutes)
		routeGroup.GET("/:id", r.getRoute)
		routeGroup.PUT("/:id", r.updateRoute)
		routeGroup.DELETE("/:id", r.deleteRoute)
	}

	stationGroup := r.engine.Group("/api/v1/stations")
	{
		stationGroup.POST("", r.createStation)
		stationGroup.POST("/import", r.importStations)
		stationGroup.GET("", r.listStations)
		stationGroup.GET("/:id", r.getStation)
		stationGroup.PUT("/:id", r.updateStation)
		stationGroup.DELETE("/:id", r.deleteStation)
		stationGroup.GET("/route/:routeID", r.getStationsByRoute)
	}

	vehicleCapacityGroup := r.engine.Group("/api/v1/vehicle-capacities")
	{
		vehicleCapacityGroup.POST("", r.createVehicleCapacity)
		vehicleCapacityGroup.GET("", r.listVehicleCapacities)
		vehicleCapacityGroup.GET("/:id", r.getVehicleCapacity)
		vehicleCapacityGroup.PUT("/:id", r.updateVehicleCapacity)
		vehicleCapacityGroup.DELETE("/:id", r.deleteVehicleCapacity)
	}

	queueCountGroup := r.engine.Group("/api/v1/queue-counts")
	{
		queueCountGroup.POST("", r.createQueueCount)
		queueCountGroup.GET("", r.listQueueCounts)
		queueCountGroup.GET("/:id", r.getQueueCount)
		queueCountGroup.PUT("/:id", r.updateQueueCount)
		queueCountGroup.DELETE("/:id", r.deleteQueueCount)
		queueCountGroup.GET("/station/:stationID", r.getQueueCountsByStation)
	}

	temporaryVehicleGroup := r.engine.Group("/api/v1/temporary-vehicles")
	{
		temporaryVehicleGroup.POST("", r.createTemporaryVehicle)
		temporaryVehicleGroup.GET("", r.listTemporaryVehicles)
		temporaryVehicleGroup.PUT("/:id", r.updateTemporaryVehicle)
	}

	departureTimeGroup := r.engine.Group("/api/v1/departure-times")
	{
		departureTimeGroup.POST("", r.createDepartureTime)
		departureTimeGroup.GET("", r.listDepartureTimes)
		departureTimeGroup.GET("/:id", r.getDepartureTime)
		departureTimeGroup.PUT("/:id", r.updateDepartureTime)
		departureTimeGroup.DELETE("/:id", r.deleteDepartureTime)
		departureTimeGroup.GET("/route/:routeID", r.getDepartureTimesByRoute)
	}

	rideFeedbackGroup := r.engine.Group("/api/v1/ride-feedbacks")
	{
		rideFeedbackGroup.POST("", r.createRideFeedback)
		rideFeedbackGroup.GET("", r.listRideFeedbacks)
		rideFeedbackGroup.PUT("/:id", r.updateRideFeedback)
		rideFeedbackGroup.DELETE("/:id", r.deleteRideFeedback)
	}

	ruleConfigGroup := r.engine.Group("/api/v1/rule-configs")
	{
		ruleConfigGroup.POST("", r.createRuleConfig)
		ruleConfigGroup.GET("", r.listRuleConfigs)
		ruleConfigGroup.GET("/active", r.getActiveRules)
		ruleConfigGroup.GET("/:id", r.getRuleConfig)
		ruleConfigGroup.PUT("/:id", r.updateRuleConfig)
		ruleConfigGroup.DELETE("/:id", r.deleteRuleConfig)
	}

	domainGroup := r.engine.Group("/api/v1/domain")
	{
		domainGroup.POST("/predict-queue", r.predictQueue)
		domainGroup.POST("/additional-vehicle-suggestion", r.getAdditionalVehicleSuggestion)
		domainGroup.POST("/check-capacity", r.checkQueueCapacity)
	}

	statisticsGroup := r.engine.Group("/api/v1/statistics")
	{
		statisticsGroup.GET("/waiting-time", r.getAverageWaitingTime)
		statisticsGroup.GET("/load-rate", r.getLoadRate)
	}

	snapshotGroup := r.engine.Group("/api/v1/snapshots")
	{
		snapshotGroup.POST("", r.createSnapshot)
		snapshotGroup.GET("", r.listSnapshots)
		snapshotGroup.GET("/station/:stationID", r.getSnapshotsByStation)
		snapshotGroup.GET("/date-range", r.getSnapshotsByDateRange)
	}

	exceptionGroup := r.engine.Group("/api/v1/exceptions")
	{
		exceptionGroup.GET("", r.listExceptions)
		exceptionGroup.GET("/pending", r.listPendingExceptions)
		exceptionGroup.PUT("/:id/handle", r.handleException)
	}

	transitionGroup := r.engine.Group("/api/v1/transitions")
	{
		transitionGroup.POST("", r.transitionStatus)
		transitionGroup.GET("/history", r.getTransitionHistory)
	}

	auditLogGroup := r.engine.Group("/api/v1/audit-logs")
	{
		auditLogGroup.GET("", r.listAuditLogs)
		auditLogGroup.GET("/entity", r.getLogsByEntity)
		auditLogGroup.GET("/batch/:batchID", r.getLogsByBatchID)
		auditLogGroup.GET("/date-range", r.getLogsByDateRange)
	}

	return r.engine
}

func (r *Router) createRoute(c *gin.Context) {
	var dto schemas.ShuttleRouteCreateDTO
	if err := c.ShouldBindJSON(&dto); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	
	route, err := r.routeService.CreateRoute(dto, c.GetHeader("X-Operator"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	
	c.JSON(http.StatusCreated, route)
}

func (r *Router) getRoute(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 32)
	route, err := r.routeService.GetRoute(uint(id))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "route not found"})
		return
	}
	
	c.JSON(http.StatusOK, route)
}

func (r *Router) listRoutes(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "10"))
	
	routes, total, err := r.routeService.ListRoutes(page, pageSize)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	
	c.JSON(http.StatusOK, gin.H{
		"data":      routes,
		"total":     total,
		"page":      page,
		"page_size": pageSize,
	})
}

func (r *Router) updateRoute(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 32)
	var dto schemas.ShuttleRouteUpdateDTO
	if err := c.ShouldBindJSON(&dto); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	
	route, err := r.routeService.UpdateRoute(uint(id), dto, c.GetHeader("X-Operator"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	
	c.JSON(http.StatusOK, route)
}

func (r *Router) deleteRoute(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 32)
	err := r.routeService.DeleteRoute(uint(id), c.GetHeader("X-Operator"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	
	c.JSON(http.StatusOK, gin.H{"message": "deleted successfully"})
}

func (r *Router) createStation(c *gin.Context) {
	var dto schemas.WaitingStationCreateDTO
	if err := c.ShouldBindJSON(&dto); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	
	station, err := r.stationService.CreateStation(dto, c.GetHeader("X-Operator"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	
	c.JSON(http.StatusCreated, station)
}

func (r *Router) importStations(c *gin.Context) {
	var dtos []schemas.StationImportDTO
	if err := c.ShouldBindJSON(&dtos); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	
	batchID, _ := strconv.ParseUint(c.GetHeader("X-Batch-ID"), 10, 32)
	
	result := r.stationService.ImportStations(dtos, uint(batchID), c.GetHeader("X-Operator"))
	
	c.JSON(http.StatusOK, result)
}

func (r *Router) getStation(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 32)
	station, err := r.stationService.GetStation(uint(id))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "station not found"})
		return
	}
	
	c.JSON(http.StatusOK, station)
}

func (r *Router) listStations(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "10"))
	
	stations, total, err := r.stationService.ListStations(page, pageSize)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	
	c.JSON(http.StatusOK, gin.H{
		"data":      stations,
		"total":     total,
		"page":      page,
		"page_size": pageSize,
	})
}

func (r *Router) getStationsByRoute(c *gin.Context) {
	routeID, _ := strconv.ParseUint(c.Param("routeID"), 10, 32)
	stations, err := r.stationService.ListStationsByRouteID(uint(routeID))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	
	c.JSON(http.StatusOK, gin.H{"data": stations})
}

func (r *Router) updateStation(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 32)
	var dto schemas.WaitingStationUpdateDTO
	if err := c.ShouldBindJSON(&dto); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	
	station, err := r.stationService.UpdateStation(uint(id), dto, c.GetHeader("X-Operator"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	
	c.JSON(http.StatusOK, station)
}

func (r *Router) deleteStation(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 32)
	err := r.stationService.DeleteStation(uint(id), c.GetHeader("X-Operator"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	
	c.JSON(http.StatusOK, gin.H{"message": "deleted successfully"})
}

func (r *Router) createVehicleCapacity(c *gin.Context) {
	var dto schemas.VehicleCapacityCreateDTO
	if err := c.ShouldBindJSON(&dto); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	
	vehicle, err := r.vehicleCapacitySvc.CreateVehicleCapacity(dto, c.GetHeader("X-Operator"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	
	c.JSON(http.StatusCreated, vehicle)
}

func (r *Router) getVehicleCapacity(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 32)
	vehicle, err := r.vehicleCapacitySvc.GetVehicleCapacity(uint(id))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "vehicle capacity not found"})
		return
	}
	
	c.JSON(http.StatusOK, vehicle)
}

func (r *Router) listVehicleCapacities(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "10"))
	
	vehicles, total, err := r.vehicleCapacitySvc.ListVehicleCapacities(page, pageSize)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	
	c.JSON(http.StatusOK, gin.H{
		"data":      vehicles,
		"total":     total,
		"page":      page,
		"page_size": pageSize,
	})
}

func (r *Router) updateVehicleCapacity(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 32)
	var dto schemas.VehicleCapacityUpdateDTO
	if err := c.ShouldBindJSON(&dto); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	
	vehicle, err := r.vehicleCapacitySvc.UpdateVehicleCapacity(uint(id), dto, c.GetHeader("X-Operator"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	
	c.JSON(http.StatusOK, vehicle)
}

func (r *Router) deleteVehicleCapacity(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 32)
	err := r.vehicleCapacitySvc.DeleteVehicleCapacity(uint(id), c.GetHeader("X-Operator"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	
	c.JSON(http.StatusOK, gin.H{"message": "deleted successfully"})
}

func (r *Router) createQueueCount(c *gin.Context) {
	var dto schemas.QueueCountCreateDTO
	if err := c.ShouldBindJSON(&dto); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	
	queue, err := r.queueCountSvc.CreateQueueCount(dto, c.GetHeader("X-Operator"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	
	c.JSON(http.StatusCreated, queue)
}

func (r *Router) getQueueCount(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 32)
	queue, err := r.queueCountSvc.GetQueueCount(uint(id))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "queue count not found"})
		return
	}
	
	c.JSON(http.StatusOK, queue)
}

func (r *Router) listQueueCounts(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "10"))
	
	queues, total, err := r.queueCountSvc.ListQueueCounts(page, pageSize)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	
	c.JSON(http.StatusOK, gin.H{
		"data":      queues,
		"total":     total,
		"page":      page,
		"page_size": pageSize,
	})
}

func (r *Router) getQueueCountsByStation(c *gin.Context) {
	stationID, _ := strconv.ParseUint(c.Param("stationID"), 10, 32)
	queues, err := r.queueCountSvc.GetQueueCountsByStation(uint(stationID))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	
	c.JSON(http.StatusOK, gin.H{"data": queues})
}

func (r *Router) updateQueueCount(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 32)
	var dto schemas.QueueCountUpdateDTO
	if err := c.ShouldBindJSON(&dto); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	
	queue, err := r.queueCountSvc.UpdateQueueCount(uint(id), dto, c.GetHeader("X-Operator"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	
	c.JSON(http.StatusOK, queue)
}

func (r *Router) deleteQueueCount(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 32)
	err := r.queueCountSvc.DeleteQueueCount(uint(id), c.GetHeader("X-Operator"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	
	c.JSON(http.StatusOK, gin.H{"message": "deleted successfully"})
}

func (r *Router) createTemporaryVehicle(c *gin.Context) {
	var dto schemas.TemporaryVehicleCreateDTO
	if err := c.ShouldBindJSON(&dto); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	
	vehicle, err := r.additionalVehicleSvc.CreateTemporaryVehicle(dto, c.GetHeader("X-Operator"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	
	c.JSON(http.StatusCreated, vehicle)
}

func (r *Router) listTemporaryVehicles(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "10"))
	
	vehicles, total, err := r.additionalVehicleSvc.ListTemporaryVehicles(page, pageSize)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	
	c.JSON(http.StatusOK, gin.H{
		"data":      vehicles,
		"total":     total,
		"page":      page,
		"page_size": pageSize,
	})
}

func (r *Router) updateTemporaryVehicle(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 32)
	var dto schemas.TemporaryVehicleUpdateDTO
	if err := c.ShouldBindJSON(&dto); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	
	vehicle, err := r.additionalVehicleSvc.UpdateTemporaryVehicle(uint(id), dto)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	
	c.JSON(http.StatusOK, vehicle)
}

func (r *Router) createDepartureTime(c *gin.Context) {
	var dto schemas.DepartureTimeCreateDTO
	if err := c.ShouldBindJSON(&dto); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	
	departure, err := r.departureTimeSvc.CreateDepartureTime(dto, c.GetHeader("X-Operator"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	
	c.JSON(http.StatusCreated, departure)
}

func (r *Router) getDepartureTime(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 32)
	departure, err := r.departureTimeSvc.GetDepartureTime(uint(id))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "departure time not found"})
		return
	}
	
	c.JSON(http.StatusOK, departure)
}

func (r *Router) listDepartureTimes(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "10"))
	
	departures, total, err := r.departureTimeSvc.ListDepartureTimes(page, pageSize)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	
	c.JSON(http.StatusOK, gin.H{
		"data":      departures,
		"total":     total,
		"page":      page,
		"page_size": pageSize,
	})
}

func (r *Router) getDepartureTimesByRoute(c *gin.Context) {
	routeID, _ := strconv.ParseUint(c.Param("routeID"), 10, 32)
	departures, err := r.departureTimeSvc.ListDepartureTimesByRoute(uint(routeID))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	
	c.JSON(http.StatusOK, gin.H{"data": departures})
}

func (r *Router) updateDepartureTime(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 32)
	var dto schemas.DepartureTimeUpdateDTO
	if err := c.ShouldBindJSON(&dto); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	
	departure, err := r.departureTimeSvc.UpdateDepartureTime(uint(id), dto, c.GetHeader("X-Operator"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	
	c.JSON(http.StatusOK, departure)
}

func (r *Router) deleteDepartureTime(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 32)
	err := r.departureTimeSvc.DeleteDepartureTime(uint(id), c.GetHeader("X-Operator"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	
	c.JSON(http.StatusOK, gin.H{"message": "deleted successfully"})
}

func (r *Router) createRideFeedback(c *gin.Context) {
	var dto schemas.RideFeedbackCreateDTO
	if err := c.ShouldBindJSON(&dto); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	
	feedback, err := r.rideFeedbackSvc.CreateRideFeedback(dto, c.GetHeader("X-Operator"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	
	c.JSON(http.StatusCreated, feedback)
}

func (r *Router) listRideFeedbacks(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "10"))
	
	feedbacks, total, err := r.rideFeedbackSvc.ListRideFeedbacks(page, pageSize)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	
	c.JSON(http.StatusOK, gin.H{
		"data":      feedbacks,
		"total":     total,
		"page":      page,
		"page_size": pageSize,
	})
}

func (r *Router) updateRideFeedback(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 32)
	var dto schemas.RideFeedbackUpdateDTO
	if err := c.ShouldBindJSON(&dto); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	
	feedback, err := r.rideFeedbackSvc.UpdateRideFeedback(uint(id), dto, c.GetHeader("X-Operator"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	
	c.JSON(http.StatusOK, feedback)
}

func (r *Router) deleteRideFeedback(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 32)
	err := r.rideFeedbackSvc.DeleteRideFeedback(uint(id), c.GetHeader("X-Operator"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	
	c.JSON(http.StatusOK, gin.H{"message": "deleted successfully"})
}

func (r *Router) createRuleConfig(c *gin.Context) {
	var dto schemas.RuleConfigCreateDTO
	if err := c.ShouldBindJSON(&dto); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	
	rule, err := r.ruleConfigSvc.CreateRuleConfig(dto, c.GetHeader("X-Operator"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	
	c.JSON(http.StatusCreated, rule)
}

func (r *Router) getRuleConfig(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 32)
	rule, err := r.ruleConfigSvc.GetRuleConfig(uint(id))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "rule config not found"})
		return
	}
	
	c.JSON(http.StatusOK, rule)
}

func (r *Router) listRuleConfigs(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "10"))
	
	rules, total, err := r.ruleConfigSvc.ListRuleConfigs(page, pageSize)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	
	c.JSON(http.StatusOK, gin.H{
		"data":      rules,
		"total":     total,
		"page":      page,
		"page_size": pageSize,
	})
}

func (r *Router) getActiveRules(c *gin.Context) {
	rules, err := r.ruleConfigSvc.GetActiveRules()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	
	c.JSON(http.StatusOK, gin.H{"data": rules})
}

func (r *Router) updateRuleConfig(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 32)
	var dto schemas.RuleConfigUpdateDTO
	if err := c.ShouldBindJSON(&dto); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	
	rule, err := r.ruleConfigSvc.UpdateRuleConfig(uint(id), dto, c.GetHeader("X-Operator"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	
	c.JSON(http.StatusOK, rule)
}

func (r *Router) deleteRuleConfig(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 32)
	err := r.ruleConfigSvc.DeleteRuleConfig(uint(id), c.GetHeader("X-Operator"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	
	c.JSON(http.StatusOK, gin.H{"message": "deleted successfully"})
}

func (r *Router) predictQueue(c *gin.Context) {
	var dto schemas.QueuePredictionDTO
	if err := c.ShouldBindJSON(&dto); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	
	result, err := r.queuePredictionSvc.PredictQueue(dto)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	
	c.JSON(http.StatusOK, result)
}

func (r *Router) getAdditionalVehicleSuggestion(c *gin.Context) {
	var dto schemas.AdditionalVehicleSuggestionDTO
	if err := c.ShouldBindJSON(&dto); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	
	result, err := r.additionalVehicleSvc.CalculateSuggestion(dto)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	
	c.JSON(http.StatusOK, result)
}

func (r *Router) checkQueueCapacity(c *gin.Context) {
	var dto schemas.QueueCapacityCheckDTO
	if err := c.ShouldBindJSON(&dto); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	
	result, err := r.capacityCheckSvc.CheckCapacity(dto)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	
	c.JSON(http.StatusOK, result)
}

func (r *Router) getAverageWaitingTime(c *gin.Context) {
	var dto schemas.WaitingTimeStatDTO
	if err := c.ShouldBindQuery(&dto); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	
	results, err := r.statisticsSvc.GetAverageWaitingTime(dto)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	
	c.JSON(http.StatusOK, gin.H{"data": results})
}

func (r *Router) getLoadRate(c *gin.Context) {
	var dto schemas.LoadRateStatDTO
	if err := c.ShouldBindQuery(&dto); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	
	results, err := r.statisticsSvc.GetLoadRate(dto)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	
	c.JSON(http.StatusOK, gin.H{"data": results})
}

func (r *Router) createSnapshot(c *gin.Context) {
	var req struct {
		StationID uint   `json:"station_id" binding:"required"`
		BatchID   uint   `json:"batch_id"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	
	snapshot, err := r.snapshotSvc.CreateSnapshot(req.StationID, req.BatchID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	
	c.JSON(http.StatusCreated, snapshot)
}

func (r *Router) listSnapshots(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "10"))
	
	snapshots, total, err := r.snapshotSvc.ListSnapshots(page, pageSize)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	
	c.JSON(http.StatusOK, gin.H{
		"data":      snapshots,
		"total":     total,
		"page":      page,
		"page_size": pageSize,
	})
}

func (r *Router) getSnapshotsByStation(c *gin.Context) {
	stationID, _ := strconv.ParseUint(c.Param("stationID"), 10, 32)
	snapshots, err := r.snapshotSvc.ListSnapshotsByStation(uint(stationID))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	
	c.JSON(http.StatusOK, gin.H{"data": snapshots})
}

func (r *Router) getSnapshotsByDateRange(c *gin.Context) {
	startDate := c.Query("start_date")
	endDate := c.Query("end_date")
	
	snapshots, err := r.snapshotSvc.ListSnapshotsByDateRange(startDate, endDate)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	
	c.JSON(http.StatusOK, gin.H{"data": snapshots})
}

func (r *Router) listExceptions(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "10"))
	
	exceptions, total, err := r.capacityCheckSvc.ListExceptions(page, pageSize)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	
	c.JSON(http.StatusOK, gin.H{
		"data":      exceptions,
		"total":     total,
		"page":      page,
		"page_size": pageSize,
	})
}

func (r *Router) listPendingExceptions(c *gin.Context) {
	exceptions, err := r.capacityCheckSvc.ListPendingExceptions()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	
	c.JSON(http.StatusOK, gin.H{"data": exceptions})
}

func (r *Router) handleException(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 32)
	
	var req struct {
		Handler string `json:"handler" binding:"required"`
		Result  string `json:"result" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	
	err := r.capacityCheckSvc.HandleException(uint(id), req.Handler, req.Result)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	
	c.JSON(http.StatusOK, gin.H{"message": "exception handled"})
}

func (r *Router) transitionStatus(c *gin.Context) {
	var req schemas.StatusTransitionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	
	err := r.transitionSvc.TransitionStatus(req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	
	c.JSON(http.StatusOK, gin.H{"message": "status transitioned"})
}

func (r *Router) getTransitionHistory(c *gin.Context) {
	entityType := c.Query("entity_type")
	entityID, _ := strconv.ParseUint(c.Query("entity_id"), 10, 32)
	
	history, err := r.transitionSvc.GetTransitionHistory(entityType, uint(entityID))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	
	c.JSON(http.StatusOK, gin.H{"data": history})
}

func (r *Router) listAuditLogs(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "10"))
	
	logs, total, err := r.auditLogSvc.ListLogs(page, pageSize)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	
	c.JSON(http.StatusOK, gin.H{
		"data":      logs,
		"total":     total,
		"page":      page,
		"page_size": pageSize,
	})
}

func (r *Router) getLogsByEntity(c *gin.Context) {
	entityType := c.Query("entity_type")
	entityID, _ := strconv.ParseUint(c.Query("entity_id"), 10, 32)
	
	logs, err := r.auditLogSvc.GetLogsByEntity(entityType, uint(entityID))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	
	c.JSON(http.StatusOK, gin.H{"data": logs})
}

func (r *Router) getLogsByBatchID(c *gin.Context) {
	batchID, _ := strconv.ParseUint(c.Param("batchID"), 10, 32)
	
	logs, err := r.auditLogSvc.GetLogsByBatchID(uint(batchID))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	
	c.JSON(http.StatusOK, gin.H{"data": logs})
}

func (r *Router) getLogsByDateRange(c *gin.Context) {
	startDate := c.Query("start_date")
	endDate := c.Query("end_date")
	
	logs, err := r.auditLogSvc.GetLogsByDateRange(startDate, endDate)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	
	c.JSON(http.StatusOK, gin.H{"data": logs})
}

func (r *Router) GetEngine() *gin.Engine {
	return r.engine
}
