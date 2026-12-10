package resilience_test

import (
	"errors"
	"testing"

	"notification-agent/internal/resilience"
)

func TestCircuitBreakerManager_Execute_Success(t *testing.T) {
	cbm := resilience.NewCircuitBreakerManager([]string{"EMAIL"})

	err := cbm.Execute("EMAIL", func() error {
		return nil
	})

	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}
}

func TestCircuitBreakerManager_Execute_UnregisteredChannel(t *testing.T) {
	cbm := resilience.NewCircuitBreakerManager([]string{"EMAIL"})

	err := cbm.Execute("SMS", func() error {
		return nil
	})

	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}
}

func TestCircuitBreakerManager_Execute_Failure(t *testing.T) {
	cbm := resilience.NewCircuitBreakerManager([]string{"EMAIL"})

	expectedErr := errors.New("simulated error")
	err := cbm.Execute("EMAIL", func() error {
		return expectedErr
	})

	if err != expectedErr {
		t.Fatalf("expected %v, got %v", expectedErr, err)
	}
}
