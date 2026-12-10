package messaging_test

import (
	"testing"

	"notification-agent/internal/messaging"
)

func TestNewServiceBusClient_InvalidConnectionString(t *testing.T) {
	_, err := messaging.NewServiceBusClient("invalid-conn-string", "queue")
	if err == nil {
		t.Fatal("expected error for invalid connection string, got nil")
	}
}
