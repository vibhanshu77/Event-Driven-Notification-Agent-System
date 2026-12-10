package repository_test

import (
	"context"
	"database/sql"
	"testing"

	"notification-agent/internal/domain"
	"notification-agent/internal/repository"
)

func TestNewPostgresRepository(t *testing.T) {
	repo := repository.NewPostgresRepository(&sql.DB{})
	if repo == nil {
		t.Fatal("expected repo to be initialized")
	}
}

func TestPostgresRepository_Save_NilDB(t *testing.T) {
	repo := repository.NewPostgresRepository(nil)

	defer func() {
		if r := recover(); r == nil {
			t.Errorf("The code did not panic when using nil db")
		}
	}()

	n := &domain.Notification{
		Recipient: "test",
	}
	_ = repo.Save(context.Background(), n)
}
