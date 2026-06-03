package seed

import (
	"shuttle-bus-management/src/models"
	"gorm.io/gorm"
	"time"
	"fmt"
)

func GenerateSeedData(db *gorm.DB) error {
	if err := seedRoutes(db); err != nil {
		return err
	}
	
	if err := seedStations(db); err != nil {
		return err
	}
	
	if err := seedVehicleCapacities(db); err != nil {
		return err
	}
	
	if err := seedQueueCounts(db); err != nil {
		return err
	}
	
	if err := seedTemporaryVehicles(db); err != nil {
		return err
	}
	
	if err := seedDepartureTimes(db); err != nil {
		return err
	}
	
	if err := seedRideFeedbacks(db); err != nil {
		return err
	}
	
	if err := seedRuleConfigs(db); err != nil {
		return err
	}
	
	if err := seedExceptionEvents(db); err != nil {
		return err
	}
	
	return nil
}

func VerifySeedData(db *gorm.DB) (map[string]int, error) {
	result := make(map[string]int)
	
	var routeCount int64
	db.Model(&models.ShuttleRoute{}).Count(&routeCount)
	result["routes"] = int(routeCount)
	
	var stationCount int64
	db.Model(&models.WaitingStation{}).Count(&stationCount)
	result["stations"] = int(stationCount)
	
	var vehicleCount int64
	db.Model(&models.VehicleCapacity{}).Count(&vehicleCount)
	result["vehicles"] = int(vehicleCount)
	
	var queueCount int64
	db.Model(&models.QueueCount{}).Count(&queueCount)
	result["queues"] = int(queueCount)
	
	var tempVehicleCount int64
	db.Model(&models.TemporaryVehicle{}).Count(&tempVehicleCount)
	result["temp_vehicles"] = int(tempVehicleCount)
	
	var departureCount int64
	db.Model(&models.DepartureTime{}).Count(&departureCount)
	result["departures"] = int(departureCount)
	
	var feedbackCount int64
	db.Model(&models.RideFeedback{}).Count(&feedbackCount)
	result["feedbacks"] = int(feedbackCount)
	
	var ruleCount int64
	db.Model(&models.RuleConfig{}).Count(&ruleCount)
	result["rules"] = int(ruleCount)
	
	var exceptionCount int64
	db.Model(&models.ExceptionEvent{}).Count(&exceptionCount)
	result["exceptions"] = int(exceptionCount)
	
	return result, nil
}

func PrintSeedSummary(db *gorm.DB) {
	results, err := VerifySeedData(db)
	if err != nil {
		fmt.Printf("Error verifying seed data: %v\n", err)
		return
	}
	
	fmt.Println("\n=== Seed Data Summary ===")
	for entity, count := range results {
		fmt.Printf("%s: %d\n", entity, count)
	}
	fmt.Println("=========================\n")
}

func ResetDatabase(db *gorm.DB) error {
	tables := []string{
		"audit_logs",
		"queue_snapshots",
		"exception_events",
		"rule_configs",
		"ride_feedbacks",
		"departure_times",
		"temporary_vehicles",
		"queue_counts",
		"vehicle_capacities",
		"waiting_stations",
		"shuttle_routes",
		"status_transitions",
	}
	
	for _, table := range tables {
		if err := db.Exec("DELETE FROM " + table).Error; err != nil {
			return err
		}
	}
	
	return nil
}
