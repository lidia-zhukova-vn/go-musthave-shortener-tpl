package main

import (
	"log"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/lidia-zhukova-vn/go-musthave-shortener-tpl.git/internal/config"
	"github.com/lidia-zhukova-vn/go-musthave-shortener-tpl.git/internal/handler"
)

func main() {
	cfg := config.New()
	h := handler.New(cfg)
	r := chi.NewRouter()

	r.Post("/", h.AddNewShortURL)
	r.Get("/{id}", h.GetFullURL)

	err := http.ListenAndServe(cfg.Addr.String(), r)
	if err != nil {
		log.Fatal(err)
	}
}
