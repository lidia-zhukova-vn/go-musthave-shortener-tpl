package handler

import (
	"encoding/json"
	"io"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/lidia-zhukova-vn/go-musthave-shortener-tpl.git/internal/model"
	"go.uber.org/zap"
)

type Shortener interface {
	Shorten(fullURL string) (string, error)
	Resolve(id string) (string, bool)
}

type Handler struct {
	shortener Shortener
	logger    *zap.Logger
}

func New(shortener Shortener, logger *zap.Logger) *Handler {
	return &Handler{shortener: shortener, logger: logger}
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
		h.logger.Error("shorten error", zap.Error(err))
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/plain")
	w.WriteHeader(http.StatusCreated)
	w.Write([]byte(shortURL))
}

func (h *Handler) AddNewShortURLJSON(w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()
	var body model.InputJSON
	err := json.NewDecoder(r.Body).Decode(&body)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	if body.FullURL == "" {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	var response model.OutputJSON
	response.ShortURL, err = h.shortener.Shorten(body.FullURL)
	if err != nil {
		h.logger.Error("shorten error", zap.Error(err))
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	responseJSON, err := json.Marshal(response)
	if err != nil {
		h.logger.Error("marshal error", zap.Error(err))
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	w.Write(responseJSON)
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
