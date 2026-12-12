package main

import (
	"log"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/lidia-zhukova-vn/go-musthave-shortener-tpl.git/internal/config"
	"github.com/lidia-zhukova-vn/go-musthave-shortener-tpl.git/internal/handler"
	"github.com/lidia-zhukova-vn/go-musthave-shortener-tpl.git/internal/repository"
	"github.com/lidia-zhukova-vn/go-musthave-shortener-tpl.git/internal/service/shortening"
)

func main() {
	cfg := config.New()
	store := repository.NewInMemoryURLRepository()
	shortener := shortening.NewShorteningService(store, cfg.BaseURL)
	h := handler.New(shortener)
	r := chi.NewRouter()

	r.Post("/", h.AddNewShortURL)
	r.Get("/{id}", h.GetFullURL)

	err := http.ListenAndServe(cfg.Addr.String(), r)
	if err != nil {
		log.Fatal(err)
	}
}
