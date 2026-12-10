package engine

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"math"
	"notification-agent/internal/channel"
	"notification-agent/internal/domain"
	"notification-agent/internal/resilience"
	"notification-agent/internal/telemetry"
	"time"
)

type Processor struct {
	registry *channel.Registry
	repo     domain.NotificationRepository
	cbm      *resilience.CircuitBreakerManager
}

func NewProcessor(reg *channel.Registry, repo domain.NotificationRepository) *Processor {
	cbm := resilience.NewCircuitBreakerManager([]string{"EMAIL", "SMS", "IN_APP"})

	return &Processor{
		registry: reg,
		repo:     repo,
		cbm:      cbm,
	}
}

func (p *Processor) ProcessWithRetry(ctx context.Context, n *domain.Notification) error {
	startTime := time.Now()
	_ = p.repo.Update(ctx, n.ID, "processing", "")

	sender, err := p.registry.Get(n.Channel)
	if err != nil {
		_ = p.repo.Update(ctx, n.ID, "failed", err.Error())
		return err
	}

	maxRetries := 3
	for attempt := 0; attempt <= maxRetries; attempt++ {
		execErr := p.cbm.Execute(n.Channel, func() error {
			return sender.Send(ctx, n)
		})

		if execErr == nil {
			duration := time.Since(startTime)
			telemetry.TrackDependency("ProcessNotification", "Provider API", n.Channel, true, duration)
			telemetry.TrackMetric("MessagesProcessed", 1)
			telemetry.TrackEvent("NotificationProcessed", map[string]string{
				"Channel": n.Channel,
				"Status":  "Success",
			})
			return p.repo.Update(ctx, n.ID, "delivered", "")
		}

		slog.Warn("Delivery attempt failed",
			"notification_id", n.ID,
			"attempt", attempt+1,
			"error", execErr,
		)

		if attempt < maxRetries {
			backoff := time.Duration(math.Pow(2, float64(attempt))) * time.Second
			select {
			case <-time.After(backoff):
			case <-ctx.Done():
				return ctx.Err()
			}
		}
	}

	dlqErr := fmt.Sprintf("Dead-lettered after %d attempts", maxRetries+1)

	duration := time.Since(startTime)
	telemetry.TrackDependency("ProcessNotification", "Provider API", n.Channel, false, duration)
	telemetry.TrackMetric("ProcessingFailures", 1)
	telemetry.TrackEvent("NotificationProcessed", map[string]string{
		"Channel": n.Channel,
		"Status":  "Failed",
		"Reason":  dlqErr,
	})

	_ = p.repo.Update(ctx, n.ID, "failed", dlqErr)
	return errors.New(dlqErr)
}
