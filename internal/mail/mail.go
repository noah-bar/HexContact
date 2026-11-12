package mail

import (
	"mime"
	"net/smtp"
	"strings"
)

type Config struct {
	Host     string
	Port     string
	Username string
	Password string
	From     string
	To       string
}

type Sender struct {
	cfg Config
}

func NewSender(cfg Config) *Sender {
	if cfg.From == "" {
		cfg.From = cfg.Username
	}
	return &Sender{cfg: cfg}
}

func (sender *Sender) Send(subject, body, replyTo string) error {
	auth := smtp.PlainAuth("", sender.cfg.Username, sender.cfg.Password, sender.cfg.Host)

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

	return smtp.SendMail(
		sender.cfg.Host+":"+sender.cfg.Port,
		auth,
		sender.cfg.From,
		[]string{sender.cfg.To},
		[]byte(msg.String()),
	)
}
