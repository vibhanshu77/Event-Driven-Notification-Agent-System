package channel_test

import (
	"context"
	"os"
	"testing"

	"github.com/joho/godotenv"
	"notification-agent/internal/channel"
	"notification-agent/internal/domain"
)

func init() {
	_ = godotenv.Load("../../../../.env.local")
}

func TestEmailChannel_Send_Success(t *testing.T) {
	apiKey := os.Getenv("SENDGRID_API_KEY")
	if apiKey == "" {
		t.Skip("Skipping test because SENDGRID_API_KEY is not set")
	}
	emailChannel := channel.NewEmailChannel(apiKey)

	payload := domain.Notification{
		Recipient:  "vibhanshuverma.0707@gmail.com",
		Channel:    "EMAIL",
		TemplateID: "welcome-email",
		Payload: map[string]interface{}{
			"name": "Alex",
			"code": "4819",
		},
	}

	err := emailChannel.Send(context.Background(), &payload)
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}
}

func TestEmailChannel_MissingTemplate(t *testing.T) {
	apiKey := os.Getenv("SENDGRID_API_KEY")
	if apiKey == "" {
		apiKey = "dummy-api-key"
	}
	emailChannel := channel.NewEmailChannel(apiKey)

	payload := domain.Notification{
		Recipient:  "vibhanshuverma.0707@gmail.com",
		Channel:    "EMAIL",
		TemplateID: "non-existent-template",
	}

	err := emailChannel.Send(context.Background(), &payload)
	if err == nil {
		t.Fatal("expected error for missing template, got nil")
	}
}
