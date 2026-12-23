package main

import (
	"context"
	"log"
	"time"

	"github.com/Pana77/euprava/backend/internal/config"
	"github.com/Pana77/euprava/backend/internal/database"
	"github.com/Pana77/euprava/backend/seed"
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
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		log.Fatal(err)
	}
	defer tx.Rollback()
	if _, err = tx.ExecContext(ctx, seed.DemoSQL); err != nil {
		log.Fatal(err)
	}
	if err = tx.Commit(); err != nil {
		log.Fatal(err)
	}
	log.Print("Demonstration data loaded")
}
