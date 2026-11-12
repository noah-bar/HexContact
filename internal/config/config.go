package config

import (
	"fmt"
	"os"

	"hex-tech.ch/hex-contact/internal/env"
	"hex-tech.ch/hex-contact/internal/mail"
)

type Config struct {
	Mail mail.Config
}

func Load() (Config, error) {
	if err := env.Load(".env"); err != nil {
		return Config{}, fmt.Errorf("load .env: %w", err)
	}

	return Config{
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
