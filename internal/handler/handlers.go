package handlers

import (
	"fmt"
	"io"
	"net/http"
)

var urls map[string]string

func AddNewShortUrl(w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()
	body, err := io.ReadAll(r.Body)
	if err != nil {
		fmt.Println("проблема с телом post")
	}
	fullUrl := string(body)
	shortUrl := fullUrl
	urls[shortUrl] = fullUrl
	w.WriteHeader(http.StatusCreated)
	w.Write([]byte(shortUrl))
}

func GetFullUrl(w http.ResponseWriter, r *http.Request) {
	shortUrl := r.PathValue("id")
	fullUrl := urls[shortUrl]
	http.Redirect(w, r, fullUrl, http.StatusTemporaryRedirect)
}
