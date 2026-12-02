package database

import (
	"articlesvc-kd7/internal/config"
	"context"
	"os"
	"testing"
	"time"
)

func TestNewPool(t *testing.T) {
	dsn := os.Getenv("DATABASE_DSN")
	if dsn == "" {
		t.Skip("DATABASE_DSN is not set")
	}

	ctx, cancel := context.WithTimeout(
		context.Background(),
		5*time.Second,
	)
	defer cancel()

	cfg := config.DatabaseConfig{
		DSN:      dsn,
		MaxConns: 5,
		MinConns: 0,
	}

	pool, err := NewPool(ctx, cfg)
	if err != nil {
		t.Fatalf("NewPool() error = %v", err)
	}
	defer pool.Close()

}
