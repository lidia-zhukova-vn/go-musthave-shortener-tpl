package handlers

import (
	"crypto/sha256"
	"encoding/base64"
	"io"
	"net/http"

	"github.com/go-chi/chi/v5"
	config "github.com/lidia-zhukova-vn/go-musthave-shortener-tpl.git/internal/config"
)

var URLs = make(map[string]string)

const (
	shortURLLength = 8
)

func AddNewShortURL(w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()
	body, err := io.ReadAll(r.Body)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	fullURL := string(body)
	id, shortURL := generateNewShortURL(fullURL)
	if found, ok := URLs[id]; !ok {
		URLs[id] = fullURL
	} else if found != fullURL {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/plain")
	w.WriteHeader(http.StatusCreated)
	w.Write([]byte(shortURL))
}

func GetFullURL(w http.ResponseWriter, r *http.Request) {
	shortURL := chi.URLParam(r, "id")
	fullURL, ok := URLs[shortURL]
	if !ok {
		http.NotFound(w, r)
		return
	}
	http.Redirect(w, r, fullURL, http.StatusTemporaryRedirect)
}

func generateNewShortURL(fullURL string) (string, string) {
	id := generateHash(fullURL)
	shortURL := config.Cfg.BaseURL + "/" + id
	return id, shortURL
}

func generateHash(fullURL string) string {
	hash := sha256.Sum256([]byte(fullURL))
	return base64.RawURLEncoding.EncodeToString(hash[:])[:shortURLLength]
}
