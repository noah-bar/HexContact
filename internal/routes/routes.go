package routes

import (
	"net/http"
	"time"

	"hex-tech.ch/hex-contact/internal/clientip"
	"hex-tech.ch/hex-contact/internal/contacts"
	"hex-tech.ch/hex-contact/internal/helpers"
	"hex-tech.ch/hex-contact/internal/ratelimit"
)

type Mailer interface {
	Send(subject, body, replyTo string) error
}

type Deps struct {
	Mailer   Mailer
	ClientIP clientip.Resolver
}

func RegisterRoutes(mux *http.ServeMux, deps Deps) {
	contactsHandler := contacts.NewHandler(deps.Mailer)
	contact := ratelimit.Wrap(http.HandlerFunc(contactsHandler.Contact), 5, time.Minute, deps.ClientIP.IP)

	mux.Handle("POST /api/v1/contact", contact)
	mux.Handle("POST /api/contact", contact)
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, _ *http.Request) {
		helpers.WriteOK(w, map[string]string{"status": "ok"})
	})
}
