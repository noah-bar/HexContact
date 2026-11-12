package mail

import "testing"

func TestNewSenderDefaultsFromToUsername(t *testing.T) {
	s := NewSender(Config{Username: "user@example.com"})

	if s.cfg.From != "user@example.com" {
		t.Errorf("From = %q, want user@example.com", s.cfg.From)
	}
}

func TestNewSenderKeepsExplicitFrom(t *testing.T) {
	s := NewSender(Config{Username: "user@example.com", From: "contact@example.com"})

	if s.cfg.From != "contact@example.com" {
		t.Errorf("From = %q, want contact@example.com", s.cfg.From)
	}
}
