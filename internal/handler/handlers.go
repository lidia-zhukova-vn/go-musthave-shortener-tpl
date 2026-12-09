package handlers

import (
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"io"
	"log"
	"net/http"

	"github.com/go-chi/chi/v5"
	config "github.com/lidia-zhukova-vn/go-musthave-shortener-tpl.git/internal/config"
)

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
	id, shortURL, err := h.generateNewShortURL(fullURL)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	h.URLs[id] = fullURL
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

func (h *Handler) generateNewShortURL(fullURL string) (string, string, error) {
	wasFound := true
	//found, ok := h.URLs[id]
	id, err := generateHash(fullURL, 0)
	foundURL, wasFound := h.URLs[id]
	shortURL := h.cfg.BaseURL + "/" + id
	for startHashSlice := 1; wasFound; startHashSlice++ {
		if foundURL == fullURL || !wasFound {
			return id, shortURL, nil
		} else if err != nil {
			log.Printf("hash collision: id=%q existing=%q new=%q", id, foundURL, fullURL)
			return id, "", err
		}
		id, err = generateHash(fullURL, startHashSlice)
		foundURL, wasFound = h.URLs[id]
	}
	return id, shortURL, nil
}

func generateHash(fullURL string, start int) (string, error) {
	hash := sha256.Sum256([]byte(fullURL))
	if start+shortURLLength >= len(hash) {
		return "", errors.New("out of range")
	}
	return base64.RawURLEncoding.EncodeToString(hash[:])[start : start+shortURLLength], nil
}
