package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gbh007/pedalka/internal"
)

func envOrDefault(name, def string) string {
	v := os.Getenv(name)
	if v == "" {
		return def
	}

	return v
}

func main() {
	ctx, cancel := signal.NotifyContext(
		context.Background(),
		syscall.SIGINT,
		syscall.SIGTERM,
		syscall.SIGQUIT,
	)
	defer cancel()

	logger := slog.New(
		slog.NewJSONHandler(
			os.Stderr,
			nil,
		),
	)

	slog.SetDefault(logger)

	d, err := time.ParseDuration(envOrDefault("APP_INTERVAL", "1m"))
	if err != nil {
		logger.Error("parse app interval", "error", err)

		os.Exit(1)
	}

	app, err := internal.New(*logger, envOrDefault("APP_ADDR", ":8080"))
	if err != nil {
		logger.Error("init app", "error", err)

		os.Exit(1)
	}

	go app.RunRefresher(ctx, d)

	err = app.Run(ctx)
	if err != nil {
		logger.Error("run app", "error", err)

		os.Exit(1)
	}
}
