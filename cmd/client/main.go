package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	"notification-agent/internal/grpc/pb"
)

func main() {
	serverAddr := flag.String("server", "localhost:50051", "The server address in the format of host:port")
	notificationID := flag.String("id", "", "The ID of the notification to check")
	flag.Parse()

	if *notificationID == "" {
		log.Fatalf("notification ID is required. Use -id <uuid>")
	}

	opts := []grpc.DialOption{
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	}

	conn, err := grpc.NewClient(*serverAddr, opts...)
	if err != nil {
		log.Fatalf("fail to dial: %v", err)
	}
	defer conn.Close()

	client := pb.NewNotificationServiceClient(conn)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	req := &pb.StatusRequest{
		NotificationId: *notificationID,
	}

	res, err := client.GetNotificationsStatus(ctx, req)
	if err != nil {
		log.Fatalf("failed to get notification status: %v", err)
	}

	fmt.Printf("Notification ID: %s\n", res.Id)
	fmt.Printf("Recipient: %s\n", res.Recipient)
	fmt.Printf("Channel: %s\n", res.Channel)
	fmt.Printf("Status: %s\n", res.Status)
	if res.ErrorReason != "" {
		fmt.Printf("Error Reason: %s\n", res.ErrorReason)
	}
	if res.UpdatedAt != "" {
		fmt.Printf("Updated At: %v\n", res.UpdatedAt)
	}
}
