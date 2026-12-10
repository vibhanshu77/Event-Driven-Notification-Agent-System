package channel_test

import (
	"context"
	"testing"

	"notification-agent/internal/channel"
	"notification-agent/internal/domain"
)

func TestSMSChannel_ChannelType(t *testing.T) {
	sms := channel.NewSMSChannel("fake-sid", "fake-token", "+1234567890")
	if sms.ChannelType() != "SMS" {
		t.Errorf("expected SMS, got %s", sms.ChannelType())
	}
}

func TestSMSChannel_Send_Failure(t *testing.T) {
	sms := channel.NewSMSChannel("fake-sid", "fake-token", "+1234567890")

	payload := domain.Notification{
		Recipient: "+0987654321",
		Payload: map[string]interface{}{
			"message": "Test SMS",
		},
	}

	// Twilio will fail to authenticate with fake credentials
	err := sms.Send(context.Background(), &payload)
	if err == nil {
		t.Fatal("expected error with fake credentials, got nil")
	}
}
