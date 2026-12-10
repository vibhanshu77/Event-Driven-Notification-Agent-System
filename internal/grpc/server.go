package grpc

import (
	"context"
	"fmt"
	"net"
	"notification-agent/internal/domain"
	"notification-agent/internal/grpc/pb"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type Server struct {
	pb.UnimplementedNotificationServiceServer
	repo domain.NotificationRepository
}

func NewServer(repo domain.NotificationRepository) *Server {
	return &Server{repo: repo}
}

func (s *Server) GetNotificationsStatus(ctx context.Context, req *pb.StatusRequest) (*pb.StatusResponse, error) {
	if req.NotificationId == "" {
		return nil, status.Error(codes.InvalidArgument, "notification_id is required.")
	}

	item, err := s.repo.GetByID(ctx, req.NotificationId)
	if err != nil {
		return nil, status.Errorf(codes.NotFound, "notification %s not found", req.NotificationId)
	}

	return &pb.StatusResponse{
		Id:          item.ID,
		Recipient:   item.Recipient,
		Channel:     item.Channel,
		Status:      item.Status,
		ErrorReason: item.ErrorReason,
		UpdatedAt:   item.UpdatedAt,
	}, nil
}

func StartGRPCServer(port string, repo domain.NotificationRepository) error {
	lis, err := net.Listen("tcp", fmt.Sprintf(":%s", port))
	if err != nil {
		return err
	}
	s := grpc.NewServer()
	pb.RegisterNotificationServiceServer(s, NewServer(repo))
	return s.Serve(lis)
}
