package contacts

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/mail"
	"strings"
	"unicode/utf8"
)

const maxBodyBytes = 16 << 10

var (
	errHoneypot     = errors.New("website must be empty")
	errBodyTooLarge = errors.New("request body too large")
)

type contactRequest struct {
	FirstName string `json:"firstName"`
	LastName  string `json:"lastName"`
	Email     string `json:"email"`
	Company   string `json:"company"`
	Message   string `json:"message"`

	// Honeypot
	Website string `json:"website"`
}

func decodeContactRequest(w http.ResponseWriter, r *http.Request) (contactRequest, error) {
	var req contactRequest
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxBodyBytes)).Decode(&req); err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			return contactRequest{}, errBodyTooLarge
		}
		return contactRequest{}, err
	}
	return req, nil
}

type validationError struct {
	Code    string
	Message string
}

func (e *validationError) Error() string { return e.Message }

func invalid(code, format string, args ...any) error {
	return &validationError{Code: code, Message: fmt.Sprintf(format, args...)}
}

func (req *contactRequest) validate() error {
	req.FirstName = strings.TrimSpace(req.FirstName)
	req.LastName = strings.TrimSpace(req.LastName)
	req.Email = strings.TrimSpace(req.Email)
	req.Company = strings.TrimSpace(req.Company)
	req.Message = strings.TrimSpace(req.Message)
	req.Website = strings.TrimSpace(req.Website)

	if req.Website != "" {
		return errHoneypot
	}

	if err := validateName("firstName", "first_name", req.FirstName); err != nil {
		return err
	}
	if err := validateName("lastName", "last_name", req.LastName); err != nil {
		return err
	}
	addr, err := mail.ParseAddress(req.Email)
	if err != nil || req.Email != addr.Address {
		return invalid("email_invalid", "email is invalid")
	}

	if utf8.RuneCountInString(req.Company) > 150 {
		return invalid("company_too_long", "company is too long")
	}
	if utf8.RuneCountInString(req.Message) > 2000 {
		return invalid("message_too_long", "message is too long")
	}
	return nil
}

func validateName(field, code, value string) error {
	if value == "" {
		return invalid(code+"_required", "%s is required", field)
	}
	if strings.ContainsAny(value, "\r\n") {
		return invalid(code+"_invalid", "%s is invalid", field)
	}
	if utf8.RuneCountInString(value) > 100 {
		return invalid(code+"_too_long", "%s is too long", field)
	}
	return nil
}
