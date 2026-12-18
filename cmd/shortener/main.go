package main

import (
	"net/http"
	"os"

	"github.com/go-chi/chi/v5"
	"github.com/lidia-zhukova-vn/go-musthave-shortener-tpl.git/internal/config"
	"github.com/lidia-zhukova-vn/go-musthave-shortener-tpl.git/internal/handler"
	"github.com/lidia-zhukova-vn/go-musthave-shortener-tpl.git/internal/logger"
	"github.com/lidia-zhukova-vn/go-musthave-shortener-tpl.git/internal/middleware"
	"github.com/lidia-zhukova-vn/go-musthave-shortener-tpl.git/internal/repository"
	"github.com/lidia-zhukova-vn/go-musthave-shortener-tpl.git/internal/service/shortening"
	"go.uber.org/zap"
)

func main() {
	cfg := config.New()
	store := repository.NewInMemoryURLRepository()
	shortener := shortening.NewShorteningService(store, cfg.BaseURL)

	log, err := logger.New()
	if err != nil {
		panic(err)
	}
	defer log.Sync()

	mw := middleware.New(log)
	h := handler.New(shortener, log)
	r := chi.NewRouter()
	r.Use(mw.WithLogging)

	r.Post("/api/shorten", h.AddNewShortURLJSON)
	r.Post("/", h.AddNewShortURL)
	r.Get("/{id}", h.GetFullURL)

	err = http.ListenAndServe(cfg.Addr.String(), r)
	if err != nil {
		log.Fatal("server failed", zap.Error(err))
		_ = log.Sync()
		os.Exit(1)
	}
}
