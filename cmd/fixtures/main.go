package main

import (
	"log"

	"github.com/reinp/event-platform/backend/fixtures"
	"github.com/reinp/event-platform/backend/internal/config"
	"github.com/reinp/event-platform/backend/internal/database"
)

func main() {
	cfg := config.Load()
	if !config.IsDevelopment(cfg.Env) {
		log.Fatal("fixtures can only be loaded with APP_ENV=development or dev")
	}
	db, err := database.Connect(cfg)
	if err != nil {
		log.Fatal(err)
	}
	sqlDB, err := db.DB()
	if err != nil {
		log.Fatal(err)
	}
	defer sqlDB.Close()
	if err := fixtures.Load(db); err != nil {
		log.Fatal(err)
	}
	log.Print("Fixtures loaded: test@example.com (testuser). Existing accounts are preserved.")
}
