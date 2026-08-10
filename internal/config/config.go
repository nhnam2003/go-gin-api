package config

import (
	"errors"
	"os"
)

type Config struct {
	FirebaseProjectID string
	GoogleCredentials string
	JWTSecret         string
	Port              string
	Env               string
}

func Load() (*Config, error) {
	cfg := &Config{
		FirebaseProjectID: os.Getenv("FIREBASE_PROJECT_ID"),
		GoogleCredentials: os.Getenv("GOOGLE_APPLICATION_CREDENTIALS"),
		JWTSecret:         os.Getenv("JWT_SECRET"),
		Port:              os.Getenv("PORT"),
		Env:               os.Getenv("APP_ENV"),
	}

	if cfg.JWTSecret == "" {
		return nil, errors.New("JWT_SECRET environment variable is required")
	}

	if cfg.Port == "" {
		cfg.Port = "8080"
	}
	if cfg.Env == "" {
		cfg.Env = "development"
	}

	return cfg, nil
}

func (c *Config) IsDevelopment() bool {
	return c.Env == "development"
}
