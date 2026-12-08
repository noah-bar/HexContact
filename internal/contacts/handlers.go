package contacts

import (
	"errors"
	"fmt"
	"log"
	"net/http"

	"hex-tech.ch/hex-contact/internal/helpers"
)

type mailSender interface {
	Send(subject, body, replyTo string) error
}

type Handler struct {
	mailer mailSender
}

func NewHandler(mailer mailSender) *Handler {
	return &Handler{mailer: mailer}
}

func (h *Handler) Contact(w http.ResponseWriter, r *http.Request) {
	req, err := decodeContactRequest(w, r)
	if errors.Is(err, errBodyTooLarge) {
		helpers.WriteJSON(w, map[string]string{"error": "Request body too large"}, http.StatusRequestEntityTooLarge)
		return
	}

	if err != nil {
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

	subject := "Nouveau message de contact de " + req.FirstName + " " + req.LastName
	body := fmt.Sprintf("Prénom : %s\nNom : %s\nEmail : %s\nSociété : %s\n\n%s",
		req.FirstName, req.LastName, req.Email, req.Company, req.Message)

	if err := h.mailer.Send(subject, body, req.Email); err != nil {
		log.Printf("contact: send mail: %v", err)
		helpers.WriteJSON(w, map[string]string{"error": "Could not send message"}, http.StatusInternalServerError)
		return
	}

	helpers.WriteOK(w, map[string]string{"status": "sent"})
}
