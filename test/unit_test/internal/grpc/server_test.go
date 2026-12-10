package grpc_test

import (
	"context"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"notification-agent/internal/domain"
	grpcinternal "notification-agent/internal/grpc"
	"notification-agent/internal/grpc/pb"
	"testing"
)

type MockRepoForGRPC struct {
	domain.NotificationRepository
}

func (m *MockRepoForGRPC) GetByID(ctx context.Context, id string) (*domain.Notification, error) {
	if id == "found" {
		return &domain.Notification{ID: "found", Status: "delivered"}, nil
	}
	return nil, context.DeadlineExceeded // simulating not found error
}

func TestServer_GetNotificationsStatus(t *testing.T) {
	server := grpcinternal.NewServer(&MockRepoForGRPC{})

	// Test empty id
	_, err := server.GetNotificationsStatus(context.Background(), &pb.StatusRequest{NotificationId: ""})
	if status.Code(err) != codes.InvalidArgument {
		t.Errorf("expected InvalidArgument, got %v", err)
	}

	// Test found
	resp, err := server.GetNotificationsStatus(context.Background(), &pb.StatusRequest{NotificationId: "found"})
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}
	if resp.Status != "delivered" {
		t.Errorf("expected delivered, got %s", resp.Status)
	}

	// Test not found
	_, err = server.GetNotificationsStatus(context.Background(), &pb.StatusRequest{NotificationId: "missing"})
	if status.Code(err) != codes.NotFound {
		t.Errorf("expected NotFound, got %v", err)
	}
}
