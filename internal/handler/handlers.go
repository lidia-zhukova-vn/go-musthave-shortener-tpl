package handlers

import (
	"crypto/sha256"
	"encoding/base64"
	"io"
	"log"
	"net/http"

	"github.com/go-chi/chi/v5"
	config "github.com/lidia-zhukova-vn/go-musthave-shortener-tpl.git/internal/config"
)

//var URLs = make(map[string]string)

const (
	shortURLLength = 8
)

type Handler struct {
	cfg  *config.Config
	URLs map[string]string
}

func New(cfg *config.Config) *Handler {
	return &Handler{cfg: cfg, URLs: make(map[string]string)}
}

func (h *Handler) AddNewShortURL(w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()
	body, err := io.ReadAll(r.Body)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	fullURL := string(body)
	if fullURL == "" {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	id, shortURL := h.generateNewShortURL(fullURL)
	if found, ok := h.URLs[id]; !ok {
		h.URLs[id] = fullURL
	} else if found != fullURL {
		log.Printf("hash collision: id=%q existing=%q new=%q", id, found, fullURL)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/plain")
	w.WriteHeader(http.StatusCreated)
	w.Write([]byte(shortURL))
}

func (h *Handler) GetFullURL(w http.ResponseWriter, r *http.Request) {
	shortURL := chi.URLParam(r, "id")
	fullURL, ok := h.URLs[shortURL]
	if !ok {
		http.NotFound(w, r)
		return
	}
	http.Redirect(w, r, fullURL, http.StatusTemporaryRedirect)
}

func (h *Handler) generateNewShortURL(fullURL string) (string, string) {
	id := generateHash(fullURL)
	shortURL := h.cfg.BaseURL + "/" + id
	return id, shortURL
}

func generateHash(fullURL string) string {
	hash := sha256.Sum256([]byte(fullURL))
	return base64.RawURLEncoding.EncodeToString(hash[:])[:shortURLLength]
}
