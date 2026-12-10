package config_test

import (
	"notification-agent/internal/config"
	"os"
	"testing"
)

func TestLoadConfig(t *testing.T) {
	os.Setenv("POSTGRES_CONN", "test-db")
	os.Setenv("GRPC_PORT", "50051")
	defer os.Unsetenv("POSTGRES_CONN")
	defer os.Unsetenv("GRPC_PORT")

	cfg := config.Load()
	if cfg.DatabaseURL != "test-db" {
		t.Errorf("expected test-db, got %s", cfg.DatabaseURL)
	}
	if cfg.GrpcPort != "50051" {
		t.Errorf("expected 50051, got %s", cfg.GrpcPort)
	}
}
