package main

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	config "github.com/lidia-zhukova-vn/go-musthave-shortener-tpl.git/internal/config"
	handlers "github.com/lidia-zhukova-vn/go-musthave-shortener-tpl.git/internal/handler"
)

func main() {
	config.New()
	r := chi.NewRouter()

	r.Post("/", handlers.AddNewShortURL)
	r.Get("/{id}", handlers.GetFullURL)
	fullAddr := config.Cfg.Addr.Host + ":" + string(config.Cfg.Addr.Port)
	err := http.ListenAndServe(fullAddr, r)
	if err != nil {
		panic(err)
	}
}
