package shortening

import (
	"crypto/rand"
	"errors"

	"github.com/lidia-zhukova-vn/go-musthave-shortener-tpl.git/internal/repository"
)

const (
	idLength        = 8
	maxSaveAttempts = 10
	alphabet        = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
)

var ErrOutOfAttempts = errors.New("could not generate a unique id")

type URLRepository interface {
	Save(id, fullURL string) error
	Get(id string) (string, bool)
}

type ShortenerService struct {
	storage URLRepository
	baseURL string
}

func NewShorteningService(storage URLRepository, baseURL string) *ShortenerService {
	return &ShortenerService{storage: storage, baseURL: baseURL}
}

// Shorten сохраняет fullURL и возвращает короткую ссылку
// при конфликте id повторяет попытку с новым случайным id
// делает это ограниченное количество раз
func (s *ShortenerService) Shorten(fullURL string) (string, error) {
	for attempt := 0; attempt < maxSaveAttempts; attempt++ {
		id, err := generateID()
		if err != nil {
			return "", err
		}
		err = s.storage.Save(id, fullURL)
		if err == nil {
			return s.baseURL + "/" + id, nil
		}
		if errors.Is(err, repository.ErrIDConflict) {
			continue
		}
		return "", err
	}
	return "", ErrOutOfAttempts
}

func (s *ShortenerService) Resolve(id string) (string, bool) {
	return s.storage.Get(id)
}

func generateID() (string, error) {
	buf := make([]byte, idLength)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	for i := range buf {
		buf[i] = alphabet[int(buf[i])%len(alphabet)]
	}
	return string(buf), nil
}
