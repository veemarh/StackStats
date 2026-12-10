package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/joho/godotenv"

	"StackStats/pkg/logger"
	"StackStats/services/collector/internal/clients/data"
	"StackStats/services/collector/internal/collector"
	"StackStats/services/collector/internal/config"
	"StackStats/services/collector/internal/fetcher"
)

func main() {
	logg, file, err := logger.New("collector.log")
	if err != nil {
		os.Exit(1)
	}
	defer file.Close()

	_ = godotenv.Load("services/collector/.env")
	_ = godotenv.Load(".env")

	cfg, err := config.New()
	if err != nil {
		logg.Error("config load failed", "err", err)
		os.Exit(1)
	}

	dataClient, err := data.New(logg, cfg.DataGRPCAddr, cfg.DataHTTPAddr, 5*time.Second, 3)
	if err != nil {
		logg.Error("data client failed", "err", err)
		os.Exit(1)
	}
	defer dataClient.Close()

	f := fetcher.New(logg, cfg.StackBaseURL, cfg.StackAPIKey)
	if cfg.StackAPIKey == "" {
		logg.Warn("STACK_API_KEY is empty; Stack Exchange daily quota is very low (~300)")
	}
	col := collector.New(
		f,
		dataClient,
		logg,
		cfg.PageSize,
		cfg.PagesPerMonth,
		cfg.BackfillFromYear,
		cfg.RequestDelayMs,
	)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if cfg.Once {
		var runErr error
		if cfg.Mode == "recent" {
			runErr = col.RunRecent(ctx)
		} else {
			runErr = col.Backfill(ctx)
		}
		if runErr != nil {
			logg.Error("collector once failed", "err", runErr)
			os.Exit(1)
		}
		return
	}

	col.Run(ctx, cfg.Interval, cfg.Mode)
}
