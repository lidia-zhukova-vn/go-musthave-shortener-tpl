package main

import (
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	config "github.com/lidia-zhukova-vn/go-musthave-shortener-tpl.git/internal/config"
	handlers "github.com/lidia-zhukova-vn/go-musthave-shortener-tpl.git/internal/handler"
)

func main() {
	config.New()
	r := chi.NewRouter()

	r.Post("/", handlers.AddNewShortURL)
	r.Get("/{id}", handlers.GetFullURL)

	// Адрес — без схемы; порт — через strconv, не string()
	fullAddr := ":" + strconv.Itoa(config.Cfg.Addr.Port)
	if config.Cfg.Addr.Host != "" {
		fullAddr = config.Cfg.Addr.Host + ":" + strconv.Itoa(config.Cfg.Addr.Port)
	}

	err := http.ListenAndServe(fullAddr, r)
	if err != nil {
		panic(err)
	}
}
