package httpapi

import (
	"net/http"
	"time"

	"github.com/dahalkeyrun/streamIt/internal/config"
)

func NewServer(cfg config.Config) *http.Server {
	return &http.Server{
		Addr:              cfg.Addr,
		Handler:           newRouter(),
		ReadHeaderTimeout: 5 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
}
