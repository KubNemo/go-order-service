package logger

import (
	"log/slog"
	"os"
	"path/filepath"
	"time"
)

func loadLogger() (*slog.Logger, error) {
	logDir := "app_log"

	if err := os.MkdirAll(logDir, 0755); err != nil {
		return nil, err
	}

	fileName := time.Now().Format("2006-01-02_15-04-05.000") + ".log"
	fullPath := filepath.Join(logDir, fileName)

	file, err := os.OpenFile(fullPath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		return nil, err
	}

	handler := slog.NewTextHandler(file, &slog.HandlerOptions{
		Level: slog.LevelDebug,
	})

	log := slog.New(handler)

	log.Info("logger initialized",
		slog.String("file", fullPath),
	)
	return log, nil
}

func MustLoadLogger() *slog.Logger {
	log, err := loadLogger()
	if err != nil {
		log.Error("logger failed create", slog.Any("error", err))
		return nil
	}
	return log
}
