package logger

import (
	"log/slog"
	"os"
)

func New() *slog.Logger {
	logOpt := &slog.HandlerOptions{
		Level: slog.LevelInfo,
	}

	logger := slog.New(slog.NewJSONHandler(os.Stdout, logOpt))

	return logger
}
