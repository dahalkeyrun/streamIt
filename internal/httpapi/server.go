package httpapi

import (
	"net/http"
	"time"

	"github.com/dahalkeyrun/streamIt/internal/config"
	"github.com/dahalkeyrun/streamIt/internal/realtime"
)

func NewServer(cfg config.Config, hub *realtime.Hub) *http.Server {
	return &http.Server{
		Addr:              cfg.Addr,
		Handler:           newRouter(hub),
		ReadHeaderTimeout: 5 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
}
