package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"

	"hex-tech.ch/hex-contact/internal/env"
	"hex-tech.ch/hex-contact/internal/mail"
)

type Config struct {
	Port        string
	CORSOrigins []string
	Mail        mail.Config
}

func Load() (Config, error) {
	if err := env.Load(".env"); err != nil {
		return Config{}, fmt.Errorf("load .env: %w", err)
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "3000"
	}
	origins := []string{"*"}
	if value := os.Getenv("CORS_ORIGINS"); value != "" {
		if err := json.Unmarshal([]byte(value), &origins); err != nil {
			return Config{}, fmt.Errorf("parse CORS_ORIGINS: %w", err)
		}
		if origins == nil {
			return Config{}, errors.New("CORS_ORIGINS must be a JSON array")
		}
	}

	return Config{
		Port:        port,
		CORSOrigins: origins,
		Mail: mail.Config{
			Host:     env.Must("SMTP_HOST"),
			Port:     env.Must("SMTP_PORT"),
			Username: env.Must("SMTP_USERNAME"),
			Password: env.Must("SMTP_PASSWORD"),
			From:     os.Getenv("MAIL_FROM"),
			To:       env.Must("MAIL_TO_CONTACT"),
		},
	}, nil
}
