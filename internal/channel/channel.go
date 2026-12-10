package channel

import (
	"context"
	"fmt"
	"notification-agent/internal/domain"
	"strings"
)

type NotificationSender interface {
	Send(Ctx context.Context, n *domain.Notification) error
	ChannelType() string
}

type Registry struct {
	senders map[string]NotificationSender
}

func NewRegistry() *Registry {
	return &Registry{
		senders: make(map[string]NotificationSender),
	}
}

func (r *Registry) Register(sender NotificationSender) {
	r.senders[strings.ToUpper(sender.ChannelType())] = sender
}

func (r *Registry) Get(channelType string) (NotificationSender, error) {
	sender, exists := r.senders[strings.ToUpper(channelType)]

	if !exists {
		return nil, fmt.Errorf("Unsupported notification channel: %s", channelType)
	}

	return sender, nil
}
