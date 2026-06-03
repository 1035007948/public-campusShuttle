package database

import (
	"shuttle-bus-management/src/models"
	"gorm.io/gorm"
	"gorm.io/driver/sqlite"
	"fmt"
	"os"
)

var DB *gorm.DB

func InitDB(dbPath string) error {
	var err error
	
	if _, err = os.Stat(dbPath); os.IsNotExist(err) {
		dbDir := dbPath[:len(dbPath)-len("shuttle.db")-1]
		if err = os.MkdirAll(dbDir, 0755); err != nil {
			return fmt.Errorf("failed to create database directory: %w", err)
		}
	}

	DB, err = gorm.Open(sqlite.Open(dbPath), &gorm.Config{})
	if err != nil {
		return fmt.Errorf("failed to connect database: %w", err)
	}

	if err = AutoMigrate(DB); err != nil {
		return fmt.Errorf("failed to migrate database: %w", err)
	}

	return nil
}

func AutoMigrate(db *gorm.DB) error {
	return db.AutoMigrate(
		&models.ShuttleRoute{},
		&models.WaitingStation{},
		&models.VehicleCapacity{},
		&models.QueueCount{},
		&models.TemporaryVehicle{},
		&models.DepartureTime{},
		&models.RideFeedback{},
		&models.StatusTransition{},
		&models.RuleConfig{},
		&models.ExceptionEvent{},
		&models.AuditLog{},
		&models.QueueSnapshot{},
	)
}

func GetDB() *gorm.DB {
	return DB
}

func CloseDB() error {
	sqlDB, err := DB.DB()
	if err != nil {
		return err
	}
	return sqlDB.Close()
}
