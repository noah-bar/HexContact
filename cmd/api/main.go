package main

import (
	"log"
	"net/http"

	"hex-tech.ch/hex-contact/internal/config"
	"hex-tech.ch/hex-contact/internal/cors"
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

	addr := ":" + cfg.Port
	log.Println("listening on " + addr)
	log.Fatal(http.ListenAndServe(addr, cors.Wrap(mux, cfg.CORSOrigins)))
}
