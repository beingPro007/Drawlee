package main

import (
	"log/slog"
	"net/http"

	"drawly/internal/api"
	"drawly/internal/config"
	"drawly/internal/game"
)

func main() {
	cfg := config.Load()

	slog.Info("starting drawly", "port", cfg.Port)

	hub := game.NewHub(cfg.MaxRooms, cfg.RoundTime, cfg.GracePeriod)

	hub.StartCleanup()

	router := api.NewRouter(hub)
	mux := http.NewServeMux()
	router.RegisterRoutes(mux)

	slog.Info("server ready", "port", cfg.Port)
	err := http.ListenAndServe(":"+cfg.Port, mux)
	if err != nil {
		slog.Error("server failed", "err", err)
	}
}