package main

import (
	"context"
	"encoding/json"
	"log/slog"
	"notification-agent/internal/config"
	"notification-agent/internal/domain"
	"notification-agent/internal/logger"
	"notification-agent/internal/messaging"
	"os"
	"time"

	"github.com/joho/godotenv"
)

func main() {
	logger.Init()
	_ = godotenv.Load(".env.local", ".env")
	cfg := config.Load()
	sbClient, err := messaging.NewServiceBusClient(cfg.ServiceBusConn, cfg.QueueName)
	if err != nil {
		slog.Error("Failed to create Service Bus client: %v", "error", err)
		os.Exit(1)

	}
	defer sbClient.Close(context.Background())

	// event := domain.Notification{
	// 	Recipient:  "vibhanshuverma.0707@gmail.com",
	// 	Channel:    "email",
	// 	TemplateID: "welcome-email",
	// 	Payload: map[string]interface{}{
	// 		"name": "Vibhanshu Verma",
	// 		"code":  "154316",
	// 	},
	// 	Status: "pending",
	// }

	event := domain.Notification{
		Recipient:  "+919041394678",
		Channel:    "sms",
		TemplateID: "otp_verification",
		Payload: map[string]interface{}{
			"otp": "whatthe fuck are you doing black guy.",
		},
		Status: "failed",
	}

	// event := domain.Notification{
	// 	Recipient:  "user1",
	// 	Channel:    "in_app",
	// 	TemplateID: "request",
	// 	Payload: map[string]interface{}{
	// 		"sender":"shiv",
	// 	},
	// 	Status: "processing",
	// }

	body, err := json.Marshal(event)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err != nil {
		slog.Error("Failed to marshal event: %v", "error", err)
		os.Exit(1)

	}

	err = sbClient.SendMessage(ctx, body)
	if err != nil {
		slog.Error("Failed to send message: %v", "error", err)
		os.Exit(1)
	}

	slog.Info("Message sent successfully.")
}
