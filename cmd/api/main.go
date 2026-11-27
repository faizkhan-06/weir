package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/faizkhan-06/weir/internal/config"
	"github.com/faizkhan-06/weir/internal/platform/database"
	"github.com/faizkhan-06/weir/internal/platform/logger"
	"github.com/joho/godotenv"
)

func main() {
	if err := run(); err != nil {
		slog.Error("fatal", "err", err)
		os.Exit(1)
	}
}

func run() error {
	_ = godotenv.Load()

	log := logger.New()
	slog.SetDefault(log)

	cfg, err := config.Load()
	if err != nil {
		return err
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	db, err := database.NewPostgres(ctx, cfg.DB.URL, cfg.DB.MaxOpenConns, cfg.DB.MaxIdleConns, cfg.DB.ConnMaxLifetime, cfg.Env == "production")
	if err != nil {
		return err
	}
	defer db.Close()

	log.Info("Database Connected.")

	log.Info("Application started")

	return nil

}
