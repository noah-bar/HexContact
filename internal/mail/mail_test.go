package mail

import (
	"errors"
	"io"
	"net"
	"strings"
	"testing"
	"time"
)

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

func TestSendTimesOutOnSilentServer(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	go func() {
		conn, err := ln.Accept()
		if err != nil {
			return
		}
		defer conn.Close()
		io.Copy(io.Discard, conn)
	}()

	host, port, _ := net.SplitHostPort(ln.Addr().String())
	s := NewSender(Config{Host: host, Port: port, Username: "user@example.com", To: "to@example.com"})
	s.timeout = 200 * time.Millisecond

	start := time.Now()
	err = s.Send("subject", "body", "")
	if err == nil {
		t.Fatal("Send: want timeout error, got nil")
	}
	if elapsed := time.Since(start); elapsed > 2*time.Second {
		t.Errorf("Send took %s, want about %s", elapsed, s.timeout)
	}
	var netErr net.Error
	if !errors.As(err, &netErr) || !netErr.Timeout() {
		t.Errorf("Send error = %v, want a timeout", err)
	}
}

func TestBuildMessage(t *testing.T) {
	s := NewSender(Config{Username: "user@example.com", To: "to@example.com"})
	msg := string(s.buildMessage("Message de Zoé", "Bonjour", "bob@example.com"))

	for _, want := range []string{
		"From: user@example.com\r\n",
		"To: to@example.com\r\n",
		"Reply-To: bob@example.com\r\n",
		"Subject: =?utf-8?q?Message_de_Zo=C3=A9?=\r\n",
		"\r\n\r\nBonjour\r\n",
	} {
		if !strings.Contains(msg, want) {
			t.Errorf("message missing %q:\n%s", want, msg)
		}
	}
}
