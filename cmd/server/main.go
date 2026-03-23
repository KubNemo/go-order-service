package main

import (
	"errors"
	"net/http"

	"github.com/KubNemo/go-order-service/internal/config"
	"github.com/KubNemo/go-order-service/internal/db"
	"github.com/KubNemo/go-order-service/internal/logger"
)

const (
	APP_PORT = ":8080"
)

func main() {
	log := logger.MustLoadLogger()
	cfg := config.MustLoadConfig(log)
	db, err := db.ConnectDB(cfg, log)
	if err != nil {
		if errors.Is(err, nil) {
			log.Error("failed to connect db", err)
		}

	}
	_ = db
	mux := http.NewServeMux()
	log.Info("Order service started in port ", cfg.AppPort)
	if err := http.ListenAndServe(APP_PORT, mux); err != nil {
		panic(err)
	}
}
