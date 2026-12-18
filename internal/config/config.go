package config

import (
	"errors"
	"fmt"
	"os"
)

const (
	defaultAddr      = ":8080"
	defaultVideoPath = "./media/sample.mp4"
	defaultLogLevel  = "info"
)

type Config struct {
	Addr      string
	VideoPath string
	LogLevel  string
}

func Load() (Config, error) {
	cfg := Config{
		Addr:      envOrDefault("ADDR", defaultAddr),
		VideoPath: envOrDefault("VIDEO_PATH", defaultVideoPath),
		LogLevel:  envOrDefault("LOG_LEVEL", defaultLogLevel),
	}

	if err := validateLogLevel(cfg.LogLevel); err != nil {
		return Config{}, err
	}

	if err := validateVideoPath(cfg.VideoPath); err != nil {
		return Config{}, err
	}

	return cfg, nil
}

func envOrDefault(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

func validateLogLevel(level string) error {
	switch level {
	case "debug", "info", "warn", "error":
		return nil
	default:
		return fmt.Errorf("LOG_LEVEL must be one of debug, info, warn, error, got %q", level)
	}
}

func validateVideoPath(path string) error {
	info, err := os.Stat(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return fmt.Errorf("VIDEO_PATH %q does not exist", path)
		}
		return fmt.Errorf("stat VIDEO_PATH %q: %w", path, err)
	}

	if info.IsDir() {
		return fmt.Errorf("VIDEO_PATH %q is a directory, want a file", path)
	}

	if !info.Mode().IsRegular() {
		return fmt.Errorf("VIDEO_PATH %q is not a regular file", path)
	}

	return nil
}
