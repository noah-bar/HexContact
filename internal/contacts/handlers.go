package contacts

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"

	"hex-tech.ch/hex-contact/internal/helpers"
)

type MailSender interface {
	Send(subject, body, replyTo string) error
}

type Handler struct {
	mailer MailSender
}

func NewHandler(mailer MailSender) *Handler {
	return &Handler{mailer: mailer}
}

func (h *Handler) Contact(w http.ResponseWriter, r *http.Request) {
	var req ContactRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		helpers.WriteErr(w, map[string]string{"error": "Invalid request body"})
		return
	}

	if err := req.validate(); err != nil {
		if errors.Is(err, errHoneypot) {
			helpers.WriteOK(w, map[string]string{"status": "sent"})
			return
		}
		helpers.WriteErr(w, map[string]string{"error": err.Error()})
		return
	}

	subject := "Nouveau message de contact de " + req.Name
	body := fmt.Sprintf("Nom : %s\nEmail : %s\n\n%s", req.Name, req.Email, req.Body)

	if err := h.mailer.Send(subject, body, req.Email); err != nil {
		log.Printf("contact: send mail: %v", err)
		helpers.WriteJSON(w, map[string]string{"error": "Could not send message"}, http.StatusInternalServerError)
		return
	}

	helpers.WriteOK(w, map[string]string{"status": "sent"})
}
