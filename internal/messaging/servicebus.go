package messaging

import (
	"context"
	"fmt"

	"github.com/Azure/azure-sdk-for-go/sdk/messaging/azservicebus"
)

type ServiceBusClient struct {
	client   *azservicebus.Client
	sender   *azservicebus.Sender
	receiver *azservicebus.Receiver
}

func NewServiceBusClient(connectionString, queueName string) (*ServiceBusClient, error) {
	client, err := azservicebus.NewClientFromConnectionString(connectionString, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create service bus client: %w", err)
	}

	sender, err := client.NewSender(queueName, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create service bus sender: %w", err)
	}

	receiver, err := client.NewReceiverForQueue(queueName, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create service bus receiver: %w", err)
	}

	return &ServiceBusClient{
		client:   client,
		sender:   sender,
		receiver: receiver,
	}, nil
}

func (s *ServiceBusClient) SendMessage(ctx context.Context, message []byte) error {
	sbMessage := &azservicebus.Message{
		Body: message,
	}

	err := s.sender.SendMessage(ctx, sbMessage, nil)
	if err != nil {
		return fmt.Errorf("failed to send message: %w", err)
	}
	return nil
}

func (s *ServiceBusClient) ReceiveMessages(ctx context.Context, maxMessages int) ([]*azservicebus.ReceivedMessage, error) {
	messages, err := s.receiver.ReceiveMessages(ctx, maxMessages, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to receive messages: %w", err)
	}
	return messages, nil
}

func (s *ServiceBusClient) CompleteMessage(ctx context.Context, message *azservicebus.ReceivedMessage) error {
	err := s.receiver.CompleteMessage(ctx, message, nil)
	if err != nil {
		return fmt.Errorf("failed to complete message: %w", err)
	}
	return nil
}

func (s *ServiceBusClient) Close(ctx context.Context) error {
	if err := s.sender.Close(ctx); err != nil {
		return fmt.Errorf("failed to close sender: %w", err)
	}
	if err := s.receiver.Close(ctx); err != nil {
		return fmt.Errorf("failed to close receiver: %w", err)
	}
	if err := s.client.Close(ctx); err != nil {
		return fmt.Errorf("failed to close client: %w", err)
	}
	return nil
}
