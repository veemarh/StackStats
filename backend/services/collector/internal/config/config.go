package config

import (
	"fmt"
	"os"
	"strconv"
	"time"
)

type Config struct {
	DataGRPCAddr     string
	DataHTTPAddr     string
	StackBaseURL     string
	StackAPIKey      string
	PageSize         int
	PagesPerMonth    int
	Interval         time.Duration
	Once             bool
	Mode             string // backfill | recent
	BackfillFromYear int
	RequestDelayMs   int
}

func New() (*Config, error) {
	intervalSec, err := strconv.Atoi(getEnv("COLLECT_INTERVAL_SEC", "300"))
	if err != nil {
		return nil, fmt.Errorf("invalid COLLECT_INTERVAL_SEC: %w", err)
	}
	pageSize, err := strconv.Atoi(getEnv("PAGE_SIZE", "100"))
	if err != nil {
		return nil, fmt.Errorf("invalid PAGE_SIZE: %w", err)
	}
	// 0 = unlimited pages per month (fetch until has_more=false)
	pagesPerMonth, err := strconv.Atoi(getEnv("PAGES_PER_MONTH", "0"))
	if err != nil {
		return nil, fmt.Errorf("invalid PAGES_PER_MONTH: %w", err)
	}
	fromYear, err := strconv.Atoi(getEnv("BACKFILL_FROM_YEAR", "2019"))
	if err != nil {
		return nil, fmt.Errorf("invalid BACKFILL_FROM_YEAR: %w", err)
	}
	delayMs, err := strconv.Atoi(getEnv("REQUEST_DELAY_MS", "1500"))
	if err != nil {
		return nil, fmt.Errorf("invalid REQUEST_DELAY_MS: %w", err)
	}

	once := getEnv("COLLECT_ONCE", "false") == "true" || getEnv("COLLECT_ONCE", "0") == "1"
	mode := getEnv("COLLECT_MODE", "backfill")

	return &Config{
		DataGRPCAddr:     getEnv("DATA_GRPC_ADDR", "localhost:50052"),
		DataHTTPAddr:     getEnv("DATA_HTTP_ADDR", "http://localhost:8080"),
		StackBaseURL:     getEnv("STACK_BASE_URL", "https://api.stackexchange.com/2.3"),
		StackAPIKey:      getEnv("STACK_API_KEY", ""),
		PageSize:         pageSize,
		PagesPerMonth:    pagesPerMonth,
		Interval:         time.Duration(intervalSec) * time.Second,
		Once:             once,
		Mode:             mode,
		BackfillFromYear: fromYear,
		RequestDelayMs:   delayMs,
	}, nil
}

func getEnv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}
