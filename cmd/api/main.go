package main

import (
	"log/slog"
	"os"

	"github.com/faizkhan-06/weir/internal/platform/logger"
)

func main() {
	if err := run(); err != nil {
		slog.Error("fatal", "err", err)
		os.Exit(1)
	}
}

func run() error {
	log := logger.New()
	slog.SetDefault(log)

	log.Info("Application started")

	return nil

}
