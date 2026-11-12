package routes

import (
	"net/http"

	"hex-tech.ch/hex-contact/internal/contacts"
	"hex-tech.ch/hex-contact/internal/mail"
)

type Deps struct {
	Mailer *mail.Sender
}

func RegisterRoutes(mux *http.ServeMux, deps Deps) {
	contactsHandler := contacts.NewHandler(deps.Mailer)

	mux.HandleFunc("POST /api/contact", contactsHandler.Contact)
}
