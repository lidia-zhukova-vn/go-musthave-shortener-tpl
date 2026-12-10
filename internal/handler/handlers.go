package handler

import (
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"io"
	"log"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/lidia-zhukova-vn/go-musthave-shortener-tpl.git/internal/config"
	"github.com/lidia-zhukova-vn/go-musthave-shortener-tpl.git/internal/repository"
)

const (
	shortURLLength = 8
)

// URLRepository - абстракция хранилища коротких ссылок
// в итоге пакет хэндлеров будет зависеть от него, а не от мапы
type URLRepository interface {
	Save(id, fullURL string) error
	Get(id string) (string, bool)
}

type Handler struct {
	cfg     *config.Config
	storage URLRepository
}

func New(cfg *config.Config, store URLRepository) *Handler {
	return &Handler{cfg: cfg, storage: store}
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

	if err := h.storage.Save(id, fullURL); err != nil {
		if errors.Is(err, repository.ErrIDConflict) {
			log.Printf("hash collision: id=%q new=%q", id, fullURL)
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		// на будущее, если этот же store сможет выкидывать другие ошибки
		// например, если станет уже базой данных
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/plain")
	w.WriteHeader(http.StatusCreated)
	w.Write([]byte(shortURL))
}

func (h *Handler) GetFullURL(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	fullURL, ok := h.storage.Get(id)
	if !ok {
		http.NotFound(w, r)
		return
	}
	http.Redirect(w, r, fullURL, http.StatusTemporaryRedirect)
}

func (h *Handler) generateNewShortURL(fullURL string) (string, string, error) {
	for startHashSlice := 0; ; startHashSlice++ {
		id, err := generateHash(fullURL, startHashSlice)
		if err != nil {
			return "", "", err
		}
		foundURL, ok := h.storage.Get(id)
		if !ok {
			return id, h.cfg.BaseURL + "/" + id, nil
		}
		if foundURL == fullURL {
			return id, h.cfg.BaseURL + "/" + id, nil
		}
		// коллизия, пробуем следующий срез хэша
	}
}

func generateHash(fullURL string, start int) (string, error) {
	hash := sha256.Sum256([]byte(fullURL))
	encoded := base64.RawURLEncoding.EncodeToString(hash[:])
	if start+shortURLLength >= len(encoded) {
		return "", errors.New("out of range")
	}
	return encoded[start : start+shortURLLength], nil
}
