package handler

import (
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/lidia-zhukova-vn/go-musthave-shortener-tpl.git/internal/config"
	"github.com/lidia-zhukova-vn/go-musthave-shortener-tpl.git/internal/logger"
	"github.com/lidia-zhukova-vn/go-musthave-shortener-tpl.git/internal/repository"
	"github.com/lidia-zhukova-vn/go-musthave-shortener-tpl.git/internal/service/shortening"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var (
	testURLS = []string{
		"https://practicum.yandex.ru/",
		"https://github.com/",
	}

	testShortPatternBase = "/[A-Za-z0-9]{8}"
)

// сделать управляемую заглушку предложила нейронка
// было решено, что это действительно хорошая идея
// поскольку иначе я не знаю, как проверить ошибку 500
type fakeShortener struct {
	shortURL string
	err      error
}

func (f fakeShortener) Shorten(fullURL string) (string, error) {
	return f.shortURL, f.err
}

func (f fakeShortener) Resolve(id string) (string, bool) {
	return "", false
}

func makeJSONFullURL(url string) string {
	return fmt.Sprintf(`{"fullURL":"%s"}`, url)
}

func TestAddNewShortURL(t *testing.T) {
	log, err := logger.New()
	if err != nil {
		panic(err)
	}
	defer log.Sync()
	type expected struct {
		code       int
		expectBody bool
	}
	tests := []struct {
		name     string
		URL      string
		expected expected
		cfg      config.Config
	}{
		{
			name: "test 201.1",
			URL:  testURLS[0],
			expected: expected{
				code:       201,
				expectBody: true,
			},
			cfg: config.Config{
				Addr: config.NetAddress{
					Host: "localhost",
					Port: 8080,
				},
				BaseURL: "http://localhost:8080",
			},
		},
		{
			name: "test 201.2",
			URL:  testURLS[0],
			expected: expected{
				code:       201,
				expectBody: true,
			},
			cfg: config.Config{
				Addr: config.NetAddress{
					Host: "localhost",
					Port: 8888,
				},
				BaseURL: "http://localhost:8888",
			},
		},
		{
			name: "test 400",
			URL:  "",
			expected: expected{
				code:       400,
				expectBody: false,
			},
			cfg: config.Config{
				Addr: config.NetAddress{
					Host: "localhost",
					Port: 8080,
				},
				BaseURL: "http://localhost:8080",
			},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			storage := repository.NewInMemoryURLRepository()
			shortener := shortening.NewShorteningService(storage, test.cfg.BaseURL)
			h := New(shortener, log)

			request := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(test.URL))
			w := httptest.NewRecorder()
			h.AddNewShortURL(w, request)

			res := w.Result()
			defer res.Body.Close()
			assert.Equal(t, test.expected.code, res.StatusCode)
			if test.expected.expectBody {
				assert.Equal(t, "text/plain", res.Header.Get("Content-Type"))
				body := strings.TrimSpace(w.Body.String())

				pattern := regexp.MustCompile(`^` + regexp.QuoteMeta(test.cfg.BaseURL) + testShortPatternBase + `$`)
				t.Logf("pattern=%q body=%q", pattern.String(), body)
				assert.True(t, pattern.MatchString(body), "body=%q pattern=%q", body, pattern.String())
			}
		})
	}
}

func TestAddNewShortURLJSON(t *testing.T) {
	log, err := logger.New()
	if err != nil {
		panic(err)
	}
	defer log.Sync()
	type expected struct {
		code       int
		expectBody bool
	}
	tests := []struct {
		name      string
		inputJSON string
		shortener fakeShortener
		expected  expected
		cfg       config.Config
	}{
		{
			name:      "test 201.1",
			inputJSON: makeJSONFullURL(testURLS[0]),
			shortener: fakeShortener{shortURL: "http://localhost:8080/abc12345"},
			expected: expected{
				code:       201,
				expectBody: true,
			},
			cfg: config.Config{
				Addr: config.NetAddress{
					Host: "localhost",
					Port: 8080,
				},
				BaseURL: "http://localhost:8080",
			},
		},
		{
			name:      "test 201.2",
			inputJSON: makeJSONFullURL(testURLS[0]),
			shortener: fakeShortener{shortURL: "http://localhost:8888/abc12345"},
			expected: expected{
				code:       201,
				expectBody: true,
			},
			cfg: config.Config{
				Addr: config.NetAddress{
					Host: "localhost",
					Port: 8888,
				},
				BaseURL: "http://localhost:8888",
			},
		},
		{
			name:      "test 400 empty body",
			inputJSON: makeJSONFullURL(""),
			shortener: fakeShortener{},
			expected: expected{
				code:       400,
				expectBody: false,
			},
			cfg: config.Config{
				Addr: config.NetAddress{
					Host: "localhost",
					Port: 8080,
				},
				BaseURL: "http://localhost:8080",
			},
		},
		{
			name:      "test 400 invalid JSON",
			inputJSON: `{invalidJSON `,
			shortener: fakeShortener{},
			expected: expected{
				code:       400,
				expectBody: false,
			},
			cfg: config.Config{
				Addr: config.NetAddress{
					Host: "localhost",
					Port: 8080,
				},
				BaseURL: "http://localhost:8080",
			},
		},
		{
			name:      "test 500 shortener error",
			inputJSON: makeJSONFullURL(testURLS[0]),
			shortener: fakeShortener{err: errors.New("error")},
			expected: expected{
				code:       500,
				expectBody: false,
			},
			cfg: config.Config{
				Addr: config.NetAddress{
					Host: "localhost",
					Port: 8080,
				},
				BaseURL: "http://localhost:8080",
			},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			// storage := repository.NewInMemoryURLRepository()
			// shortener := shortening.NewShorteningService(storage, test.cfg.BaseURL)
			h := New(test.shortener, log)
			// body, _ := json.Marshal(test.inputJSON)
			request := httptest.NewRequest(http.MethodPost, "/api/shorten", strings.NewReader(test.inputJSON))
			w := httptest.NewRecorder()
			h.AddNewShortURLJSON(w, request)

			res := w.Result()
			defer res.Body.Close()
			assert.Equal(t, test.expected.code, res.StatusCode)
			if test.expected.expectBody {
				assert.Equal(t, "application/json", res.Header.Get("Content-Type"))
				body := strings.TrimSpace(w.Body.String())
				pattern := regexp.MustCompile(`^{"shortURL":"` + regexp.QuoteMeta(test.cfg.BaseURL) + testShortPatternBase + `"}$`)
				t.Logf("pattern=%q body=%q", pattern.String(), body)
				assert.True(t, pattern.MatchString(body), "body=%q pattern=%q", body, pattern.String())
			}
		})
	}
}

func TestGetFullURL(t *testing.T) {
	log, err := logger.New()
	if err != nil {
		panic(err)
	}
	defer log.Sync()
	type expected struct {
		code        int
		expectedURL string
	}
	tests := []struct {
		name          string
		expected      expected
		requestString string
		cfg           config.Config
		URLs          map[string]string
	}{
		{
			name: "test 307",
			expected: expected{
				code:        307,
				expectedURL: testURLS[0],
			},
			requestString: "/abc12345",
			cfg: config.Config{
				Addr: config.NetAddress{
					Host: "localhost",
					Port: 8080,
				},
				BaseURL: "http://localhost:8080",
			},
			URLs: map[string]string{
				"abc12345": testURLS[0],
			},
		},
		{
			name: "test 404",
			expected: expected{
				code:        404,
				expectedURL: "",
			},
			requestString: "/missing1",
			cfg: config.Config{
				Addr: config.NetAddress{
					Host: "localhost",
					Port: 8080,
				},
				BaseURL: "http://localhost:8080",
			},
			URLs: map[string]string{
				"abc12345": testURLS[0],
			},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {

			t.Parallel()
			storage := repository.NewInMemoryURLRepository()
			for id, u := range test.URLs {
				require.NoError(t, storage.Save(id, u))
			}
			shortener := shortening.NewShorteningService(storage, test.cfg.BaseURL)
			h := New(shortener, log)
			r := chi.NewRouter()
			r.Get("/{id}", h.GetFullURL)
			request := httptest.NewRequest(http.MethodGet, test.requestString, nil)
			w := httptest.NewRecorder()
			r.ServeHTTP(w, request)

			res := w.Result()
			defer res.Body.Close()
			assert.Equal(t, test.expected.code, res.StatusCode)
			require.Equal(t, test.expected.expectedURL, w.Header().Get("Location"))
		})
	}
}
