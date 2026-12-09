package repository

import (
	"sync"

	"github.com/lidia-zhukova-vn/go-musthave-shortener-tpl.git/internal/apperr"
)

// реализация хранилища id в памяти
// использует мьютекс для решения проблемы гонки

type InMemoryURLRepository struct {
	mtx  sync.RWMutex
	urls map[string]string
}

func NewInMemoryURLRepository() *InMemoryURLRepository {
	return &InMemoryURLRepository{urls: make(map[string]string)}
}

func (r *InMemoryURLRepository) Save(id, fullURL string) error {
	r.mtx.Lock()
	defer r.mtx.Unlock()

	if found, ok := r.urls[id]; ok && found != fullURL {
		return apperr.ErrIDConflict
	}
	r.urls[id] = fullURL
	return nil
}

func (r *InMemoryURLRepository) Get(id string) (string, bool) {
	r.mtx.RLock()
	defer r.mtx.RUnlock()
	v, ok := r.urls[id]
	return v, ok
}
