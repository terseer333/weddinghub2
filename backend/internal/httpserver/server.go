package httpserver

import (
	"log/slog"
	"net/http"
	"time"

	"weddinghub/backend/internal/api"
	"weddinghub/backend/internal/config"
	"weddinghub/backend/internal/store"
)

func New(cfg config.Config, logger *slog.Logger, st *store.Store) *http.Server {
	return &http.Server{
		Addr:              cfg.HTTPAddr,
		Handler:           api.New(st, logger),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
}
