package db

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/KubNemo/go-order-service/internal/config"
	"github.com/jackc/pgx/v5/pgxpool"
)

func ConnectDB(cfg *config.Config, log *slog.Logger) (*pgxpool.Pool, error) {
	dns := fmt.Sprintf("")
	pgConf, err := pgxpool.ParseConfig(dns)
	if err != nil {
		return nil, fmt.Errorf("%w", err)
	}

	pgConf.MaxConnIdleTime = time.Hour
	pgConf.MaxConnLifetime = time.Hour * 2
	pgConf.MaxConns = 30
	pgConf.MinConns = 5
	ctx, cancel := context.WithTimeout(context.Background(), time.Second*5)
	defer cancel()
	pool, err := pgxpool.NewWithConfig(ctx, pgConf)
	if err != nil {
		return nil, fmt.Errorf("")
	}
	err = pool.Ping(ctx)
	if err != nil {
		return nil, fmt.Errorf("")
	}
	log.Info("Connect in db  to sacsfull")
	return pool, nil
}
