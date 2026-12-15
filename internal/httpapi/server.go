package httpapi

import (
	"github.com/dahalkeyrun/streamIt/internal/config"

	"net/http"
)

func NewServer(cfg config.Config) *http.Server {
	return &http.Server{
		Addr:    ":" + cfg.Port,
		Handler: newRouter(),
	}
}
