package channel_test

import (
	"context"
	"testing"

	"notification-agent/internal/channel"
	"notification-agent/internal/domain"
)

func TestInAppChannel_Send(t *testing.T) {
	inApp := channel.NewInAppChannel()

	payload := domain.Notification{
		Recipient: "user123",
		Channel:   "IN_APP",
		Payload: map[string]interface{}{
			"message": "Hello World",
		},
	}

	err := inApp.Send(context.Background(), &payload)
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}

	if inApp.ChannelType() != "IN_APP" {
		t.Errorf("expected IN_APP, got %s", inApp.ChannelType())
	}
}
