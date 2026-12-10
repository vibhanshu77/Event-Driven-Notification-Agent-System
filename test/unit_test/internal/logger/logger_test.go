package logger_test

import (
	"log/slog"
	"testing"

	"notification-agent/internal/logger"
)

func TestInit(t *testing.T) {
	logger.Init()
	if logger.Log == nil {
		t.Fatal("expected Log to be initialized, got nil")
	}
	if slog.Default() != logger.Log {
		t.Error("expected default logger to be set to logger.Log")
	}
}
