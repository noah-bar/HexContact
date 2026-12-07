package contacts

import (
	"errors"
	"net/mail"
	"strings"
)

var errHoneypot = errors.New("website must be empty")

type contactRequest struct {
	Name  string `json:"name"`
	Email string `json:"email"`
	Body  string `json:"body"`

	// Honey pote
	Website string `json:"website"`
}

func (req *contactRequest) validate() error {
	req.Name = strings.TrimSpace(req.Name)
	req.Email = strings.TrimSpace(req.Email)
	req.Body = strings.TrimSpace(req.Body)
	req.Website = strings.TrimSpace(req.Website)

	if req.Website != "" {
		return errHoneypot
	}

	if req.Name == "" {
		return errors.New("name is required")
	}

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
