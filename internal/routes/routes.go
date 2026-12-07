package routes

import (
	"net/http"
	"time"

	"hex-tech.ch/hex-contact/internal/contacts"
	"hex-tech.ch/hex-contact/internal/mail"
	"hex-tech.ch/hex-contact/internal/ratelimit"
)

type Deps struct {
	Mailer *mail.Sender
}

func RegisterRoutes(mux *http.ServeMux, deps Deps) {
	contactsHandler := contacts.NewHandler(deps.Mailer)

	mux.Handle("POST /api/contact", ratelimit.Wrap(http.HandlerFunc(contactsHandler.Contact), 5, time.Minute))
}
