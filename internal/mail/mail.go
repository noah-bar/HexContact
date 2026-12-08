package mail

import (
	"crypto/tls"
	"mime"
	"net"
	"net/smtp"
	"strings"
	"time"
)

const DefaultTimeout = 15 * time.Second

type Config struct {
	Host     string
	Port     string
	Username string
	Password string
	From     string
	To       string
}

type Sender struct {
	cfg     Config
	timeout time.Duration
}

func NewSender(cfg Config) *Sender {
	if cfg.From == "" {
		cfg.From = cfg.Username
	}
	return &Sender{cfg: cfg, timeout: DefaultTimeout}
}

func (sender *Sender) Send(subject, body, replyTo string) error {
	conn, err := net.DialTimeout("tcp", net.JoinHostPort(sender.cfg.Host, sender.cfg.Port), sender.timeout)
	if err != nil {
		return err
	}
	conn.SetDeadline(time.Now().Add(sender.timeout))

	client, err := smtp.NewClient(conn, sender.cfg.Host)
	if err != nil {
		conn.Close()
		return err
	}
	defer client.Close()

	if err := client.StartTLS(&tls.Config{ServerName: sender.cfg.Host}); err != nil {
		return err
	}
	if err := client.Auth(smtp.PlainAuth("", sender.cfg.Username, sender.cfg.Password, sender.cfg.Host)); err != nil {
		return err
	}
	if err := client.Mail(sender.cfg.From); err != nil {
		return err
	}
	if err := client.Rcpt(sender.cfg.To); err != nil {
		return err
	}
	w, err := client.Data()
	if err != nil {
		return err
	}
	if _, err := w.Write(sender.buildMessage(subject, body, replyTo)); err != nil {
		return err
	}
	if err := w.Close(); err != nil {
		return err
	}
	return client.Quit()
}

func (sender *Sender) buildMessage(subject, body, replyTo string) []byte {
	var msg strings.Builder
	msg.WriteString("From: " + sender.cfg.From + "\r\n")
	msg.WriteString("To: " + sender.cfg.To + "\r\n")
	if replyTo != "" {
		msg.WriteString("Reply-To: " + replyTo + "\r\n")
	}

	msg.WriteString("Subject: " + mime.QEncoding.Encode("utf-8", subject) + "\r\n")
	msg.WriteString("MIME-Version: 1.0\r\n")
	msg.WriteString("Content-Type: text/plain; charset=UTF-8\r\n")
	msg.WriteString("\r\n")
	msg.WriteString(body + "\r\n")
	return []byte(msg.String())
}
