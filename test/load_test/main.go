package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"sync"
	"time"

	"github.com/Azure/azure-sdk-for-go/sdk/messaging/azservicebus"
	"github.com/google/uuid"
	"github.com/joho/godotenv"
)

type Notification struct {
	ID        string `json:"id"`
	Recipient string `json:"recipient"`
	Message   string `json:"message"`
	Channel   string `json:"channel"`
}

func main() {
	_ = godotenv.Load(".env.local")

	connStr := os.Getenv("SERVICE_BUS_CONN")
	queueName := os.Getenv("SERVICE_BUS_QUEUE")

	if connStr == "" || queueName == "" {
		log.Fatal("SERVICE_BUS_CONN or SERVICE_BUS_QUEUE is missing")
	}

	client, err := azservicebus.NewClientFromConnectionString(connStr, nil)
	if err != nil {
		log.Fatalf("Failed to create Service Bus client: %v", err)
	}
	defer client.Close(context.Background())

	sender, err := client.NewSender(queueName, nil)
	if err != nil {
		log.Fatalf("Failed to create sender: %v", err)
	}
	defer sender.Close(context.Background())

	numMessages := 50 // We use 50 to avoid any Azure throttling on free tiers
	log.Printf("Starting Load Test: Firing %d in_app messages to %s...", numMessages, queueName)

	start := time.Now()

	var wg sync.WaitGroup
	wg.Add(numMessages)

	for i := 0; i < numMessages; i++ {
		go func(index int) {
			defer wg.Done()

			id := uuid.New().String()
			n := Notification{
				ID:        id,
				Recipient: fmt.Sprintf("user-%d", index),
				Message:   fmt.Sprintf("Load test message %d", index),
				Channel:   "in_app", // Use in_app to bypass Twilio/SendGrid limits
			}

			body, _ := json.Marshal(n)
			message := &azservicebus.Message{
				Body: body,
			}

			err := sender.SendMessage(context.Background(), message, nil)
			if err != nil {
				log.Printf("Failed to send message %d: %v", index, err)
			}
		}(i)
	}

	wg.Wait()
	duration := time.Since(start)

	log.Printf("✅ Load Test Complete!")
	log.Printf("Published %d messages in %v", numMessages, duration)
	log.Printf("Throughput: %.2f msgs/sec", float64(numMessages)/duration.Seconds())
	log.Println("Now wait a few seconds and check Application Insights dashboard for processing metrics!")
}
