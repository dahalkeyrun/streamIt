package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func tempVideo(t *testing.T) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "sample.mp4")
	if err := os.WriteFile(path, []byte("placeholder"), 0o600); err != nil {
		t.Fatalf("write temp video: %v", err)
	}
	return path
}

func TestLoadValid(t *testing.T) {
	t.Setenv("ADDR", "127.0.0.1:9090")
	t.Setenv("VIDEO_PATH", tempVideo(t))
	t.Setenv("LOG_LEVEL", "debug")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if cfg.Addr != "127.0.0.1:9090" {
		t.Errorf("Addr = %q, want %q", cfg.Addr, "127.0.0.1:9090")
	}
	if cfg.LogLevel != "debug" {
		t.Errorf("LogLevel = %q, want %q", cfg.LogLevel, "debug")
	}
}

func TestLoadInvalidLogLevel(t *testing.T) {
	t.Setenv("VIDEO_PATH", tempVideo(t))
	t.Setenv("LOG_LEVEL", "verbose")

	_, err := Load()
	if err == nil || !strings.Contains(err.Error(), "LOG_LEVEL") {
		t.Fatalf("Load() error = %v, want LOG_LEVEL error", err)
	}
}

func TestLoadMissingVideo(t *testing.T) {
	t.Setenv("VIDEO_PATH", filepath.Join(t.TempDir(), "missing.mp4"))
	t.Setenv("LOG_LEVEL", "info")

	_, err := Load()
	if err == nil || !strings.Contains(err.Error(), "does not exist") {
		t.Fatalf("Load() error = %v, want does-not-exist error", err)
	}
}

func TestLoadVideoIsDirectory(t *testing.T) {
	t.Setenv("VIDEO_PATH", t.TempDir())
	t.Setenv("LOG_LEVEL", "info")

	_, err := Load()
	if err == nil || !strings.Contains(err.Error(), "is a directory") {
		t.Fatalf("Load() error = %v, want is-a-directory error", err)
	}
}
