package domain

import (
	"context"
)

type Notification struct {
	ID          string                 `json:"id"`
	Recipient   string                 `json:"recipient"`
	Channel     string                 `json:"channel"`
	TemplateID  string                 `json:"template_id"`
	Payload     map[string]interface{} `json:"payload"`
	Status      string                 `json:"status"`
	RetryCount  int                    `json:"retry_count"`
	ErrorReason string                 `json:"error_reason,omitempty"`
	CreatedAt   string                 `json:"created_at"`
	UpdatedAt   string                 `json:"updated_at"`
}

type NotificationRepository interface {
	Save(ctx context.Context, notification *Notification) error
	GetByID(ctx context.Context, id string) (*Notification, error)
	Update(ctx context.Context, id, status, errReason string) error
}
