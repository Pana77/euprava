package main

import (
	"context"
	"log"
	"time"

	"github.com/Pana77/euprava/backend/internal/config"
	"github.com/Pana77/euprava/backend/internal/database"
	"github.com/Pana77/euprava/backend/migrations"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}
	db, err := database.Connect(cfg.DatabaseURL)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	if err := migrations.Apply(ctx, db); err != nil {
		log.Fatal(err)
	}
	log.Print("Migrations applied")
}
