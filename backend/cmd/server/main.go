package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/Pana77/euprava/backend/internal/auth"
	"github.com/Pana77/euprava/backend/internal/config"
	"github.com/Pana77/euprava/backend/internal/database"
	"github.com/Pana77/euprava/backend/internal/routes"
	"github.com/Pana77/euprava/backend/internal/workflow"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		slog.Error("Invalid configuration")
		os.Exit(1)
	}
	db, err := database.Connect(cfg.DatabaseURL)
	if err != nil {
		slog.Error("Database connection failed")
		os.Exit(1)
	}
	defer db.Close()
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	service := workflow.Service{DB: db}
	go func() {
		ticker := time.NewTicker(5 * time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				batch, cancel := context.WithTimeout(ctx, 4*time.Second)
				_, err := service.DeliverNotifications(batch)
				cancel()
				if err != nil && ctx.Err() == nil {
					slog.Error("Notification processing failed")
				}
			}
		}
	}()
	verifier := auth.NewVerifier(os.Getenv("OIDC_ISSUER"), os.Getenv("OIDC_JWKS_URL"), os.Getenv("OIDC_AUDIENCE"))
	server := &http.Server{Addr: cfg.Address, Handler: routes.New(db, verifier), ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 15 * time.Second, WriteTimeout: 30 * time.Second, IdleTimeout: 60 * time.Second}
	go func() {
		<-ctx.Done()
		shutdown, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		_ = server.Shutdown(shutdown)
	}()
	slog.Info("Starting API", "address", cfg.Address)
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		slog.Error("HTTP server failed")
		os.Exit(1)
	}
}
