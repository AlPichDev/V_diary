package config

import (
	"fmt"
	"os"
)

type Config struct {
	ServiceName string
	GRPCPort    string
	HTTPPort    string

	DBHost     string
	DBPort     string
	DBName     string
	DBUser     string
	DBPassword string

	RabbitMQURL string

	AuthServiceAddr    string
	DiaryServiceAddr   string
	StorageServiceAddr string
	SearchServiceAddr  string

	LogLevel string
	AppEnv   string
}

func Load() *Config {
	return &Config{
		ServiceName: env("SERVICE_NAME", "admin-service"),
		GRPCPort:    env("GRPC_PORT", "50056"),
		HTTPPort:    env("HTTP_PORT", "8086"),
		DBHost:      env("POSTGRES_HOST", "localhost"),
		DBPort:      env("POSTGRES_PORT", "5432"),
		DBName:      env("POSTGRES_DB", "auth_db"),
		DBUser:      env("POSTGRES_USER", "postgres"),
		DBPassword:  env("POSTGRES_PASSWORD", "postgres"),
		RabbitMQURL: env("RABBITMQ_URL", "amqp://guest:guest@localhost:5672/"),

		AuthServiceAddr:    env("AUTH_SERVICE_ADDR", "localhost:50051"),
		DiaryServiceAddr:   env("DIARY_SERVICE_ADDR", "localhost:50052"),
		StorageServiceAddr: env("STORAGE_SERVICE_ADDR", "localhost:50053"),
		SearchServiceAddr:  env("SEARCH_SERVICE_ADDR", "localhost:50054"),

		LogLevel: env("LOG_LEVEL", "info"),
		AppEnv:   env("APP_ENV", "development"),
	}
}

func (c *Config) DSN() string {
	return fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=disable", c.DBHost, c.DBPort, c.DBUser, c.DBPassword, c.DBName)
}

func env(k, fallback string) string {
	v := os.Getenv(k)
	if v == "" {
		return fallback
	}
	return v
}
