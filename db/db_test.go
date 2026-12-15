package db

import (
	"context"
	"testing"
	"time"
)

func TestConnectMissingDatabase(t *testing.T) {
	t.Setenv("DB_HOST", "127.0.0.1")
	t.Setenv("DB_PORT", "1")
	t.Setenv("DB_USER", "user")
	t.Setenv("DB_PASSWORD", "password")
	t.Setenv("DB_NAME", "database")

	ctx, cancel := context.WithTimeout(context.Background(), 500*time.Millisecond)
	defer cancel()

	database, err := Connect(ctx)
	if err == nil {
		_ = database.Close()
		t.Fatal("Connect() error = nil, want error")
	}
	if database != nil {
		t.Fatal("Connect() returned non-nil DB on error")
	}
}
