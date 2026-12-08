package main

import (
	"log"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/lidia-zhukova-vn/go-musthave-shortener-tpl.git/internal/config"
	handlers "github.com/lidia-zhukova-vn/go-musthave-shortener-tpl.git/internal/handler"
)

func main() {
	config.New()
	h := handlers.New(config.Cfg)
	r := chi.NewRouter()

	r.Post("/", h.AddNewShortURL)
	r.Get("/{id}", h.GetFullURL)

	err := http.ListenAndServe(config.Cfg.Addr.String(), r)
	if err != nil {
		log.Fatal(err)
	}
}
