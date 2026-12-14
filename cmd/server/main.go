package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"dfserver/cmd/config"
)

func main() {
	log := newLogger()
	slog.SetDefault(log)

	cfg, err := config.Load()
	if err != nil {
		log.Error("load config", "err", err)
		os.Exit(1)
	}
	if err := cfg.Validate(); err != nil {
		log.Error("validate config", "err", err)
		os.Exit(1)
	}

	log = newLoggerWithLevel(cfg.Debug)
	slog.SetDefault(log)

	log.Info("config loaded",
		"addr", cfg.Addr,
		"http_addr", cfg.HTTPAddr,
		"env", cfg.Environment,
		"debug", cfg.Debug,
		"storage_dir", cfg.StorageDir,
		"shutdown_timeout", cfg.ShutdownTimeout.String(),
	)

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	srv, err := New(cfg, log)
	if err != nil {
		log.Error("init server", "err", err)
		os.Exit(1)
	}

	if err := srv.Start(ctx); err != nil {
		log.Error("server failed", "err", err)
		os.Exit(1)
	}

	log.Info("server stopped")
}

func newLogger() *slog.Logger {
	return slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	}))
}

func newLoggerWithLevel(debug bool) *slog.Logger {
	level := slog.LevelInfo
	if debug {
		level = slog.LevelDebug
	}
	return slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: level,
	}))
}

var _ = time.Second
