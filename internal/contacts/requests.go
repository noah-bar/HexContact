package contacts

import (
	"errors"
	"net/mail"
	"strings"
)

type ContactRequest struct {
	Name  string `json:"name"`
	Email string `json:"email"`
	Body  string `json:"body"`
}

func (req *ContactRequest) validate() error {
	req.Name = strings.TrimSpace(req.Name)
	req.Email = strings.TrimSpace(req.Email)
	req.Body = strings.TrimSpace(req.Body)

	if req.Name == "" {
		return errors.New("name is required")
	}

	// Le nom part dans l'en-tête Subject : on refuse les retours à la ligne
	// pour empêcher l'injection d'en-têtes (ex. "Bob\r\nBcc: x@y.com").
	if strings.ContainsAny(req.Name, "\r\n") {
		return errors.New("name is invalid")
	}

	if len(req.Name) > 100 {
		return errors.New("name is too long")
	}

	addr, err := mail.ParseAddress(req.Email)
	if err != nil || req.Email != addr.Address {
		return errors.New("email is invalid")
	}

	if len(req.Body) > 5000 {
		return errors.New("body is too long")
	}

	return nil
}
