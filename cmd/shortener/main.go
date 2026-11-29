package main

import (
	"fmt"
	"io"
	"net/http"
)

var urls map[string]string

func addNewShortUrl(w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()
	body, err := io.ReadAll(r.Body)
	if err != nil {
		fmt.Println("проблема с телом post")
	}
	fullUrl := string(body)
	shortUrl := fullUrl
	urls[shortUrl] = fullUrl
	w.Write([]byte(shortUrl))
}

func getFullUrl(w http.ResponseWriter, r *http.Request) {
	shortUrl := r.PathValue("id")
	fullUrl := urls[shortUrl]
	w.Write([]byte(fullUrl))

}

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /", addNewShortUrl)
	mux.HandleFunc("GET /{id}", getFullUrl)

	err := http.ListenAndServe(`:8080`, mux)
	if err != nil {
		panic(err)
	}
}
