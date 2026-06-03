package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"shuttle-bus-management/src/database"
	"shuttle-bus-management/src/seed"
)

func main() {
	var action string
	var dbPath string
	
	flag.StringVar(&action, "action", "init", "Action to perform: init, reset, verify")
	flag.StringVar(&dbPath, "db", "./data/shuttle.db", "Database file path")
	flag.Parse()
	
	switch action {
	case "init":
		initializeDatabase(dbPath)
	case "reset":
		resetDatabase(dbPath)
	case "verify":
		verifyDatabase(dbPath)
	default:
		log.Fatalf("Unknown action: %s", action)
	}
}

func initializeDatabase(dbPath string) {
	log.Printf("Initializing database at: %s", dbPath)
	
	dbDir := dbPath[:len(dbPath)-len("shuttle.db")-1]
	if err := os.MkdirAll(dbDir, 0755); err != nil {
		log.Printf("Warning: could not create database directory: %v", err)
	}
	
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
	
	log.Println("Database initialization complete!")
}

func resetDatabase(dbPath string) {
	log.Printf("Resetting database at: %s", dbPath)
	
	if err := database.InitDB(dbPath); err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}
	
	db := database.GetDB()
	
	log.Println("Resetting database...")
	if err := seed.ResetDatabase(db); err != nil {
		log.Fatalf("Failed to reset database: %v", err)
	}
	
	log.Println("Seeding fresh data...")
	if err := seed.SeedData(db); err != nil {
		log.Fatalf("Failed to seed data: %v", err)
	}
	
	seed.PrintSeedSummary(db)
	
	log.Println("Database reset complete!")
}

func verifyDatabase(dbPath string) {
	log.Printf("Verifying database at: %s", dbPath)
	
	if err := database.InitDB(dbPath); err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}
	
	db := database.GetDB()
	
	results, err := seed.VerifySeedData(db)
	if err != nil {
		log.Fatalf("Failed to verify database: %v", err)
	}
	
	fmt.Println("\n=== Database Verification Results ===")
	total := 0
	for entity, count := range results {
		fmt.Printf("%s: %d\n", entity, count)
		total += count
	}
	fmt.Printf("\nTotal records: %d\n",=============================
	
	if total >= 40 {
		fmt.Println("✓ Seed data verification PASSED")
	} else {
		fmt.Println("✗ Seed data verification FAILED - insufficient records")
	}
}
