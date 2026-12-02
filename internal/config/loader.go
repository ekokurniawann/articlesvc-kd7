package config

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

func Load(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read config file: %w", err)
	}

	var cfg Config

	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("decode config file: %w", err)
	}

	if err := loadEnv(&cfg); err != nil {
		return nil, err
	}

	return &cfg, nil
}

func loadEnv(cfg *Config) error {
	appEnv, ok := os.LookupEnv("APP_ENV")
	if !ok || appEnv == "" {
		return fmt.Errorf("APP_ENV is required")
	}

	dsn, ok := os.LookupEnv("DATABASE_DSN")
	if !ok || dsn == "" {
		return fmt.Errorf("DATABASE_DSN is required")
	}

	cfg.App.Env = appEnv
	cfg.Database.DSN = dsn

	return nil
}
