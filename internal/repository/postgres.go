package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"notification-agent/internal/domain"

	_ "github.com/lib/pq"
)

type PostgresRepository struct {
	db *sql.DB
}

func NewPostgresRepository(db *sql.DB) *PostgresRepository {
	return &PostgresRepository{db: db}
}

func (r *PostgresRepository) Save(ctx context.Context, n *domain.Notification) error {
	query := `
		INSERT INTO notifications (recipient, channel, template_id, payload, status)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id, created_at, updated_at
	`
	payloadJSON, err := json.Marshal(n.Payload)
	if err != nil {
		return fmt.Errorf("failed to marshal payload: %w", err)
	}

	status := n.Status
	if status == "" {
		status = "pending"
		n.Status = status
	}

	return r.db.QueryRowContext(ctx, query, n.Recipient, n.Channel, n.TemplateID, payloadJSON, status).Scan(&n.ID, &n.CreatedAt, &n.UpdatedAt)
}

func (r *PostgresRepository) GetByID(ctx context.Context, id string) (*domain.Notification, error) {
	query := `
		SELECT id, recipient, channel, template_id, payload, status, retry_count, error_reason, created_at, updated_at
		FROM notifications
		WHERE id = $1
	`
	row := r.db.QueryRowContext(ctx, query, id)

	var n domain.Notification
	var payloadJSON []byte
	var errorReason sql.NullString

	err := row.Scan(&n.ID, &n.Recipient, &n.Channel, &n.TemplateID, &payloadJSON, &n.Status, &n.RetryCount, &errorReason, &n.CreatedAt, &n.UpdatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("notification not found: %w", err)
		}
		return nil, fmt.Errorf("failed to get notification by ID: %w", err)
	}

	if errorReason.Valid {
		n.ErrorReason = errorReason.String
	}

	err = json.Unmarshal(payloadJSON, &n.Payload)

	if err != nil {
		return nil, fmt.Errorf("failed to unmarshal payload: %w", err)
	}

	return &n, nil
}

func (r *PostgresRepository) Update(ctx context.Context, id string, status string, errorReason string) error {
	query := `
		UPDATE notifications
		SET status = $1, error_reason = $2, updated_at = NOW()
		WHERE id = $3
	`
	_, err := r.db.ExecContext(ctx, query, status, errorReason, id)
	if err != nil {
		return fmt.Errorf("Failed to update notification status: %w", err)
	}
	return nil
}
