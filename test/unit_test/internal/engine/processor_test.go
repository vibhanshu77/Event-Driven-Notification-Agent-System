package engine_test

import (
	"context"
	"errors"
	"notification-agent/internal/channel"
	"notification-agent/internal/domain"
	"notification-agent/internal/engine"
	"testing"
)

type MockRepo struct {
	updatedStatus string
}

func (m *MockRepo) Save(ctx context.Context, notification *domain.Notification) error { return nil }
func (m *MockRepo) GetByID(ctx context.Context, id string) (*domain.Notification, error) {
	return nil, nil
}
func (m *MockRepo) Update(ctx context.Context, id, status, errReason string) error {
	m.updatedStatus = status
	return nil
}

type MockSender struct {
	shouldFail bool
}

func (m *MockSender) Send(ctx context.Context, n *domain.Notification) error {
	if m.shouldFail {
		return errors.New("send failed")
	}
	return nil
}
func (m *MockSender) ChannelType() string {
	return "EMAIL"
}

func TestProcessor_ProcessWithRetry_Success(t *testing.T) {
	reg := channel.NewRegistry()
	reg.Register(&MockSender{shouldFail: false})

	repo := &MockRepo{}
	processor := engine.NewProcessor(reg, repo)

	n := &domain.Notification{
		ID:      "1",
		Channel: "EMAIL",
	}

	err := processor.ProcessWithRetry(context.Background(), n)
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}
	if repo.updatedStatus != "delivered" {
		t.Errorf("expected status delivered, got %s", repo.updatedStatus)
	}
}

func TestProcessor_ProcessWithRetry_MissingChannel(t *testing.T) {
	reg := channel.NewRegistry()
	repo := &MockRepo{}
	processor := engine.NewProcessor(reg, repo)

	n := &domain.Notification{
		ID:      "2",
		Channel: "SMS", // not registered
	}

	err := processor.ProcessWithRetry(context.Background(), n)
	if err == nil {
		t.Fatal("expected error for missing channel")
	}
	if repo.updatedStatus != "failed" {
		t.Errorf("expected status failed, got %s", repo.updatedStatus)
	}
}
