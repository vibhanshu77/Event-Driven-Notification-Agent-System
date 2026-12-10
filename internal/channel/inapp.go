package channel

import (
	"context"
	"log/slog"
	"notification-agent/internal/domain"
)

type InAppChannel struct{}

func NewInAppChannel() *InAppChannel {
	return &InAppChannel{}
}

func (i *InAppChannel) ChannelType() string {
	return "IN_APP"
}

func (i *InAppChannel) Send(ctx context.Context, n *domain.Notification) error {
	slog.Info("In-App alert stored in inbox", "user_id", n.Recipient, "payload", n.Payload)
	return nil
}
