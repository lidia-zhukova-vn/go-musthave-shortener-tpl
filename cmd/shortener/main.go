package main

import (
	"net/http"

	handlers "github.com/lidia-zhukova-vn/go-musthave-shortener-tpl.git/internal/handler"
)

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /", handlers.AddNewShortUrl)
	mux.HandleFunc("GET /{id}", handlers.GetFullUrl)

	err := http.ListenAndServe(`:8080`, mux)
	if err != nil {
		panic(err)
	}
}
