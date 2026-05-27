package main

import (
	"log/slog"
	"os"

	"github.com/zergolf1994/go-platform/internal/config"
	"github.com/zergolf1994/go-platform/internal/handler"
	"github.com/zergolf1994/go-platform/internal/server"
	"github.com/zergolf1994/go-platform/internal/service"
	"github.com/zergolf1994/goose"
)

func main() {
	// ─── Logger ──────────────────────────────────────────────────
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	}))
	slog.SetDefault(logger)

	// ─── Config ──────────────────────────────────────────────────
	cfg, err := config.Load()
	if err != nil {
		slog.Error("failed to load config", "error", err)
		os.Exit(1)
	}

	slog.Info("config loaded", "env", cfg.Env, "port", cfg.Port)

	// ─── MongoDB (goose) ─────────────────────────────────────────
	if err := goose.Connect(cfg.DatabaseURL); err != nil {
		slog.Error("failed to connect MongoDB", "error", err)
		os.Exit(1)
	}
	defer goose.Close()
	slog.Info("MongoDB connected")

	// ─── Services ────────────────────────────────────────────────
	svc := service.NewServices(cfg)

	// ─── HTTP Server ─────────────────────────────────────────────
	router := handler.NewRouter(svc, cfg)
	server.Start(router, cfg.Port)
}
