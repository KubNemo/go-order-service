package config

import (
	"log/slog"
	"os"

	"github.com/joho/godotenv"
)

type ConfigDB struct {
	Host     string
	Port     string
	User     string
	Password string
	Name     string
}

type Config struct {
	DB      ConfigDB
	AppPort string
}

func getEnv(key string) string {
	return os.Getenv(key)
}

func loadConfig(log *slog.Logger) (*Config, error) {
	err := godotenv.Load()
	if err != nil {
		log.Warn("no .env file found, using system env", slog.Any("err", err))
	}

	cfg := &Config{
		DB: ConfigDB{
			Host:     getEnv("POSTGRES_HOST"),
			Port:     getEnv("POSTGRES_PORT"),
			User:     getEnv("POSTGRES_USER"),
			Password: getEnv("POSTGRES_DB"),
			Name:     getEnv("POSTGRES_DB"),
		},
		AppPort: getEnv("APP_PORT"),
	}

	return cfg, nil
}

func MustLoadConfig(log *slog.Logger) *Config {
	cfg, err := loadConfig(log)
	if err != nil {
		panic(err)
	}
	return cfg
}
