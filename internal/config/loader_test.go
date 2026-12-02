package config

import (
	"testing"
	"time"
)

func TestLoad(t *testing.T) {
	t.Setenv("APP_ENV", "development")
	t.Setenv("DATABASE_DSN", "postgres://localhost/articles")

	cfg, err := Load("../../config.yml")
	if err != nil {
		t.Fatal(err)
	}

	if cfg.App.Name != "articlesvc-kd7" {
		t.Errorf("App.Name = %q", cfg.App.Name)
	}

	if cfg.App.Env != "development" {
		t.Errorf("App.Env = %q", cfg.App.Env)
	}

	if cfg.Server.Port != 8080 {
		t.Errorf("Server.Port = %d", cfg.Server.Port)
	}

	if got := time.Duration(cfg.Server.ReadTimeout); got != 10*time.Second {
		t.Errorf("Server.ReadTimeout = %v", got)
	}

	if cfg.Database.DSN != "postgres://localhost/articles" {
		t.Errorf("Database.DSN = %q", cfg.Database.DSN)
	}

	if cfg.Database.MaxConns != 25 {
		t.Errorf("Database.MaxConns = %d, want 25", cfg.Database.MaxConns)
	}

	if cfg.Database.MinConns != 0 {
		t.Errorf("Database.MinConns = %d, want 0", cfg.Database.MinConns)
	}

	if got := time.Duration(cfg.Database.MaxConnLifetime); got != 30*time.Minute {
		t.Errorf("Database.MaxConnLifetime = %v, want 30m", got)
	}

	if got := time.Duration(cfg.Database.MaxConnIdleTime); got != 5*time.Minute {
		t.Errorf("Database.MaxConnIdleTime = %v, want 5m", got)
	}
}

func TestLoadErrors(t *testing.T) {
	tests := []struct {
		name string
		path string
		env  string
		dsn  string
	}{
		{
			name: "missing config file",
			path: "missing.yml",
			env:  "development",
			dsn:  "postgres://localhost/articles",
		},
		{
			name: "missing APP_ENV",
			path: "../../config.yml",
			dsn:  "postgres://localhost/articles",
		},
		{
			name: "missing DATABASE_DSN",
			path: "../../config.yml",
			env:  "development",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("APP_ENV", tt.env)
			t.Setenv("DATABASE_DSN", tt.dsn)

			_, err := Load(tt.path)
			if err == nil {
				t.Fatal("expected error, got nil")
			}
		})
	}
}
