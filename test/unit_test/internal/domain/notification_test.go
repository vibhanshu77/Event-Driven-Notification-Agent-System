package domain_test

import (
	"encoding/json"
	"notification-agent/internal/domain"
	"testing"
)

func TestNotification_JSONMarshaling(t *testing.T) {
	n := domain.Notification{
		ID:        "123",
		Recipient: "test@domain.com",
	}

	data, err := json.Marshal(n)
	if err != nil {
		t.Fatalf("failed to marshal: %v", err)
	}

	var n2 domain.Notification
	err = json.Unmarshal(data, &n2)
	if err != nil {
		t.Fatalf("failed to unmarshal: %v", err)
	}

	if n2.ID != "123" {
		t.Errorf("expected ID 123, got %s", n2.ID)
	}
}
