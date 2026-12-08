package config

import (
	"os"
	"slices"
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
	t.Setenv("CORS_ORIGINS", "")
	t.Setenv("TRUSTED_PROXIES", "")
	t.Setenv("HOST", "")
}

func TestLoad(t *testing.T) {
	setRequired(t)
	t.Setenv("PORT", "8080")
	t.Setenv("CORS_ORIGINS", `["https://example.ch","https://www.example.ch"]`)

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}

	if cfg.Port != "8080" {
		t.Errorf("Port = %q, want 8080", cfg.Port)
	}
	if !slices.Equal(cfg.CORSOrigins, []string{"https://example.ch", "https://www.example.ch"}) {
		t.Errorf("unexpected CORS origins: %q", cfg.CORSOrigins)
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
	if !slices.Equal(cfg.CORSOrigins, []string{"*"}) {
		t.Errorf("CORSOrigins = %q, want wildcard", cfg.CORSOrigins)
	}
}

func TestLoadTrustedProxiesAndHost(t *testing.T) {
	setRequired(t)
	t.Setenv("HOST", "127.0.0.1")
	t.Setenv("TRUSTED_PROXIES", `["127.0.0.1","172.16.0.0/12"]`)

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.Host != "127.0.0.1" {
		t.Errorf("Host = %q, want 127.0.0.1", cfg.Host)
	}
	if !slices.Equal(cfg.TrustedProxies, []string{"127.0.0.1", "172.16.0.0/12"}) {
		t.Errorf("TrustedProxies = %q", cfg.TrustedProxies)
	}
}

func TestLoadMissingRequired(t *testing.T) {
	setRequired(t)
	t.Setenv("SMTP_HOST", "")
	t.Setenv("MAIL_TO_CONTACT", "")

	_, err := Load()
	if err == nil {
		t.Fatal("Load: want error, got nil")
	}
	if got, want := err.Error(), "missing required env vars: SMTP_HOST, MAIL_TO_CONTACT"; got != want {
		t.Errorf("error = %q, want %q", got, want)
	}
}

func TestLoadInvalidList(t *testing.T) {
	setRequired(t)
	t.Setenv("TRUSTED_PROXIES", `"127.0.0.1"`)

	if _, err := Load(); err == nil {
		t.Error("Load with non-array TRUSTED_PROXIES: want error, got nil")
	}
}
