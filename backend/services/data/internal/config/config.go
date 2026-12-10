package config

import (
	"fmt"
	"os"
)

type Config struct {
	DBURI   string
	GRPCAddr string
	HTTPAddr string
}

func New() (*Config, error) {
	dbURI, err := getEnv("DB_URI")
	if err != nil {
		return nil, err
	}

	return &Config{
		DBURI:    dbURI,
		GRPCAddr: getEnvDefault("GRPC_ADDR", ":50052"),
		HTTPAddr: getEnvDefault("HTTP_ADDR", ":8080"),
	}, nil
}

func getEnv(key string) (string, error) {
	if value, ok := os.LookupEnv(key); ok && value != "" {
		return value, nil
	}
	return "", fmt.Errorf("%s is required", key)
}

func getEnvDefault(key, def string) string {
	if value, ok := os.LookupEnv(key); ok && value != "" {
		return value
	}
	return def
}
