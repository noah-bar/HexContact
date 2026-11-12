package config

import (
	"os"
	"testing"
)

func setRequired(t *testing.T) {
	t.Helper()
	t.Setenv("SMTP_HOST", "smtp.example.com")
	t.Setenv("SMTP_PORT", "587")
	t.Setenv("SMTP_USERNAME", "user@example.com")
	t.Setenv("SMTP_PASSWORD", "secret")
	t.Setenv("MAIL_TO_CONTACT", "to@example.com")
	t.Setenv("MAIL_FROM", "")
}

func TestLoad(t *testing.T) {
	setRequired(t)
	t.Setenv("PORT", "8080")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}

	if cfg.Port != "8080" {
		t.Errorf("Port = %q, want 8080", cfg.Port)
	}
	if cfg.Mail.Host != "smtp.example.com" || cfg.Mail.Port != "587" ||
		cfg.Mail.Username != "user@example.com" || cfg.Mail.Password != "secret" ||
		cfg.Mail.To != "to@example.com" {
		t.Errorf("unexpected mail config: %+v", cfg.Mail)
	}
}

func TestLoadDefaultPort(t *testing.T) {
	setRequired(t)
	t.Setenv("PORT", "")
	os.Unsetenv("PORT")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}

	if cfg.Port != "3000" {
		t.Errorf("Port = %q, want 3000", cfg.Port)
	}
}
