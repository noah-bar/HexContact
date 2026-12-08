package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"

	"hex-tech.ch/hex-contact/internal/env"
	"hex-tech.ch/hex-contact/internal/mail"
)

type Config struct {
	Host           string
	Port           string
	CORSOrigins    []string
	TrustedProxies []string
	Mail           mail.Config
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
	if err := parseList("CORS_ORIGINS", &origins); err != nil {
		return Config{}, err
	}
	var trustedProxies []string
	if err := parseList("TRUSTED_PROXIES", &trustedProxies); err != nil {
		return Config{}, err
	}

	var missing []string
	require := func(key string) string {
		value := os.Getenv(key)
		if value == "" {
			missing = append(missing, key)
		}
		return value
	}
	mailCfg := mail.Config{
		Host:     require("SMTP_HOST"),
		Port:     require("SMTP_PORT"),
		Username: require("SMTP_USERNAME"),
		Password: require("SMTP_PASSWORD"),
		From:     os.Getenv("MAIL_FROM"),
		To:       require("MAIL_TO_CONTACT"),
	}
	if len(missing) > 0 {
		return Config{}, fmt.Errorf("missing required env vars: %s", strings.Join(missing, ", "))
	}

	return Config{
		Host:           os.Getenv("HOST"),
		Port:           port,
		CORSOrigins:    origins,
		TrustedProxies: trustedProxies,
		Mail:           mailCfg,
	}, nil
}

func parseList(key string, dst *[]string) error {
	value := os.Getenv(key)
	if value == "" {
		return nil
	}
	var list []string
	if err := json.Unmarshal([]byte(value), &list); err != nil {
		return fmt.Errorf("parse %s: %w", key, err)
	}
	if list == nil {
		return errors.New(key + " must be a JSON array")
	}
	*dst = list
	return nil
}
