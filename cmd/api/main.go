package main

import (
	"log"
	"net/http"

	"hex-tech.ch/hex-contact/internal/config"
	"hex-tech.ch/hex-contact/internal/mail"
	"hex-tech.ch/hex-contact/internal/routes"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}

	sender := mail.NewSender(cfg.Mail)

	mux := http.NewServeMux()
	routes.RegisterRoutes(mux, routes.Deps{Mailer: sender})

	log.Println("listening on :3000")
	log.Fatal(http.ListenAndServe(":3000", mux))
}
