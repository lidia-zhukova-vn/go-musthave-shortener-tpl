package handler

import (
	"io"
	"log"
	"net/http"

	"github.com/go-chi/chi/v5"
)

type Shortener interface {
	Shorten(fullURL string) (string, error)
	Resolve(id string) (string, bool)
}

/* type Handler struct {
	cfg     *config.Config
	storage URLRepository
} */

type Handler struct {
	shortener Shortener
}

func New(shortener Shortener) *Handler {
	return &Handler{shortener: shortener}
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
	shortURL, err := h.shortener.Shorten(fullURL)
	if err != nil {
		log.Printf("shorten error: %v", err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/plain")
	w.WriteHeader(http.StatusCreated)
	w.Write([]byte(shortURL))
}

func (h *Handler) GetFullURL(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	fullURL, ok := h.shortener.Resolve(id)
	if !ok {
		http.NotFound(w, r)
		return
	}
	http.Redirect(w, r, fullURL, http.StatusTemporaryRedirect)
}
