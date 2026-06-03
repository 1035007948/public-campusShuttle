package main

import (
	"log"
	"shuttle-bus-management/src/database"
	"shuttle-bus-management/src/seed"
	"os"
	"fmt"
)

func main() {
	dbPath := os.Getenv("DB_PATH")
	if dbPath == "" {
		dbPath = "./data/shuttle.db"
	}
	
	log.Println("=== Database Initialization ===")
	log.Printf("Database path: %s", dbPath)
	
	dbDir := "./data"
	if err := os.MkdirAll(dbDir, 0755); err != nil {
		log.Printf("Warning: could not create database directory: %v", err)
	} else {
		log.Printf("Database directory created: %s", dbDir)
	}
	
	log.Println("Initializing database...")
	
	if err := database.InitDB(dbPath); err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}
	
	log.Println("Database initialized successfully")
	
	db := database.GetDB()
	
	log.Println("Seeding data...")
	if err := seed.SeedData(db); err != nil {
		log.Fatalf("Failed to seed data: %v", err)
	}
	
	log.Println("Seed data imported successfully")
	
	seed.PrintSeedSummary(db)
	
	log.Println("=== Database Initialization Complete ===")
	
	fmt.Println("Database initialized successfully at:", dbPath)
}
