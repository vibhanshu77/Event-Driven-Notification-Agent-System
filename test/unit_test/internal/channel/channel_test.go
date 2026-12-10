package channel_test

import (
	"context"
	"testing"

	"notification-agent/internal/channel"
	"notification-agent/internal/domain"
)

type MockSender struct {
	channelType string
}

func (m *MockSender) Send(ctx context.Context, n *domain.Notification) error {
	return nil
}
func (m *MockSender) ChannelType() string {
	return m.channelType
}

func TestRegistry_RegisterAndGet(t *testing.T) {
	registry := channel.NewRegistry()

	mockEmail := &MockSender{channelType: "EMAIL"}
	registry.Register(mockEmail)

	sender, err := registry.Get("EMAIL")
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}
	if sender.ChannelType() != "EMAIL" {
		t.Errorf("expected channel type EMAIL, got %s", sender.ChannelType())
	}

	// Test case insensitivity
	senderLower, err := registry.Get("email")
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}
	if senderLower.ChannelType() != "EMAIL" {
		t.Errorf("expected channel type EMAIL, got %s", senderLower.ChannelType())
	}
}

func TestRegistry_Get_NotFound(t *testing.T) {
	registry := channel.NewRegistry()

	_, err := registry.Get("SMS")
	if err == nil {
		t.Fatal("expected error for missing channel, got nil")
	}
}
