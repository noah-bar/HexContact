package routes

import (
	"net/http"
	"time"

	"hex-tech.ch/hex-contact/internal/contacts"
	"hex-tech.ch/hex-contact/internal/helpers"
	"hex-tech.ch/hex-contact/internal/mail"
	"hex-tech.ch/hex-contact/internal/ratelimit"
)

type Deps struct {
	Mailer *mail.Sender
}

func RegisterRoutes(mux *http.ServeMux, deps Deps) {
	contactsHandler := contacts.NewHandler(deps.Mailer)
	contact := ratelimit.Wrap(http.HandlerFunc(contactsHandler.Contact), 5, time.Minute)

	mux.Handle("POST /api/v1/contact", contact)
	mux.Handle("POST /api/contact", contact)
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, _ *http.Request) {
		helpers.WriteOK(w, map[string]string{"status": "ok"})
	})
}
