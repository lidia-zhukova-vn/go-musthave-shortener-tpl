package main

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	handlers "github.com/lidia-zhukova-vn/go-musthave-shortener-tpl.git/internal/handler"
)

func main() {
	r := chi.NewRouter()

	r.Post("/", handlers.AddNewShortURL)
	r.Get("/{id}", handlers.GetFullURL)

	err := http.ListenAndServe(`:8080`, r)
	if err != nil {
		panic(err)
	}
}
