package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"log/slog"
	"notification-agent/internal/channel"
	"notification-agent/internal/config"
	"notification-agent/internal/domain"
	"notification-agent/internal/engine"
	"notification-agent/internal/grpc"
	"notification-agent/internal/logger"
	"notification-agent/internal/messaging"
	"notification-agent/internal/repository"
	"notification-agent/internal/telemetry"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
)

func main() {
	//Initialized Structured Logging
	logger.Init()
	// Load configuration
	_ = godotenv.Load(".env", ".env.local")
	cfg := config.Load()

	// Initialize Telemetry
	telemetry.Init()
	defer telemetry.Shutdown()

	db, err := sql.Open("postgres", cfg.DatabaseURL)
	if err != nil {
		slog.Error("Failed to connect to the database:", "error", err)
		os.Exit(1)
	}
	defer db.Close()

	repo := repository.NewPostgresRepository(db)

	reg := channel.NewRegistry()
	reg.Register(channel.NewEmailChannel(cfg.SendGridAPIKey))
	reg.Register(channel.NewSMSChannel(cfg.TwilioAccountSID, cfg.TwilioAuthToken, cfg.TwilioPhone))
	reg.Register(channel.NewInAppChannel())

	proc := engine.NewProcessor(reg, repo)

	go func() {
		port := cfg.GrpcPort
		if port == "" {
			port = "50051"
		}
		slog.Info("Starting gRPC server", "port", port)
		if err := grpc.StartGRPCServer(port, repo); err != nil {
			slog.Error("Failed to start gRPC server:", "error", err)
		}
	}()

	// Initialize Service Bus client
	sbClient, err := messaging.NewServiceBusClient(cfg.ServiceBusConn, cfg.QueueName)
	if err != nil {
		slog.Error("Failed to create Service Bus client:", "error", err)
		os.Exit(1)
	}
	defer sbClient.Close(context.Background())

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	slog.Info("Agent initialized. Listening for messages...")

	for {
		select {
		case <-ctx.Done():
			slog.Info("Shutting down agent...")
			return
		default:
			msgs, err := sbClient.ReceiveMessages(ctx, 1)
			if err != nil {
				continue
			}

			if msgs == nil {
				time.Sleep(1 * time.Second) // No message received, wait before retrying
				continue
			}

			for _, msg := range msgs {
				msgToProcess := msg // capture for closure

				var notification domain.Notification
				err = json.Unmarshal(msg.Body, &notification)
				if err != nil {
					slog.Error("Invalid message format:", "error", err)
					continue
				}

				err = repo.Save(ctx, &notification)
				if err != nil {
					slog.Error("Failed to save notification:", "error", err)
					continue
				}

				slog.Info("Notification saved", "id", notification.ID, "recipient", notification.Recipient)

				notifToProcess := notification // capture for closure

				go func() {
					err := proc.ProcessWithRetry(ctx, &notifToProcess)
					if err != nil {
						slog.Error("Failed to process notification", "id", notifToProcess.ID, "error", err)
					}

					err = sbClient.CompleteMessage(ctx, msgToProcess)
					if err != nil {
						slog.Error("Failed to complete message:", "error", err)
					}
				}()
			}
		}
	}
}
