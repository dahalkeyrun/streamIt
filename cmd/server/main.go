package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/dahalkeyrun/streamIt/internal/config"
	"github.com/dahalkeyrun/streamIt/internal/httpapi"
	"github.com/dahalkeyrun/streamIt/internal/realtime"
)

func main() {

	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("config error: %v", err)
	}

	hub := realtime.NewHub()
	server := httpapi.NewServer(cfg, hub)

	serverErr := make(chan error, 1)

	sigChan := make(chan os.Signal, 1)

	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	defer signal.Stop(sigChan)

	go func() {
		serverErr <- server.ListenAndServe()
	}()

	log.Printf("Server listening on %s", cfg.Addr)

	select {
	case err := <-serverErr:

		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("Server error: %v", err)
		}
		return
	case sig := <-sigChan:
		log.Printf("Received signal: %v. Starting shutdown...", sig)
	}
	ctx, cancel := context.WithTimeout(
		context.Background(),
		10*time.Second,
	)
	defer cancel()
	if err := server.Shutdown(ctx); err != nil {
		log.Printf("Graceful shutdown failed: %v", err)

		if closeErr := server.Close(); closeErr != nil {
			log.Printf("Server close failed: %v", closeErr)
		}
	}

	log.Println("Server stopped")

}
