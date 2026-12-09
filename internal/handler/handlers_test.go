package handler

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/lidia-zhukova-vn/go-musthave-shortener-tpl.git/internal/config"
	"github.com/lidia-zhukova-vn/go-musthave-shortener-tpl.git/internal/repository"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var testURLS = []string{
	"https://practicum.yandex.ru/",
	"https://github.com/",
}

var testHashes = []string{
	generateHashForTests(testURLS[0]),
	generateHashForTests(testURLS[1]),
}

func generateHashForTests(fullURL string) string {

	id, _ := generateHash(fullURL, 0)
	return id
}

func TestAddNewShortURL(t *testing.T) {
	type expected struct {
		code        int
		contentType string
		expectedID  string
	}
	tests := []struct {
		name     string
		URL      string
		expected expected
		cfg      config.Config
		URLs     map[string]string
	}{
		{
			name: "test 201.1",
			URL:  testURLS[0],
			expected: expected{
				code:        201,
				contentType: "text/plain",
				expectedID:  testHashes[0],
			},
			cfg: config.Config{
				Addr: config.NetAddress{
					Host: "localhost",
					Port: 8080,
				},
				BaseURL: "http://localhost:8080",
			},
			URLs: make(map[string]string),
		},
		{
			name: "test 201.2",
			URL:  testURLS[0],
			expected: expected{
				code:        201,
				contentType: "text/plain",
				expectedID:  testHashes[0],
			},
			cfg: config.Config{
				Addr: config.NetAddress{
					Host: "localhost",
					Port: 8888,
				},
				BaseURL: "http://localhost:8888",
			},
			URLs: map[string]string{
				testHashes[0]: testURLS[0],
			},
		},
		{
			name: "test 400",
			URL:  "",
			expected: expected{
				code:        400,
				contentType: "",
				expectedID:  "",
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
			for id, u := range test.URLs {
				require.NoError(t, storage.Save(id, u))
			}
			h := New(&test.cfg, storage)
			request := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(test.URL))
			w := httptest.NewRecorder()
			h.AddNewShortURL(w, request)

			res := w.Result()
			// проверяем код ответа
			assert.Equal(t, test.expected.code, res.StatusCode)
			assert.Equal(t, test.expected.contentType, res.Header.Get("Content-Type"))

			// получаем и проверяем тело запроса
			resBody, err := io.ReadAll(res.Body)
			require.NoError(t, err)
			err = res.Body.Close()
			require.NoError(t, err)
			if res.StatusCode == 201 {
				assert.Equal(t, test.cfg.BaseURL+"/"+test.expected.expectedID, string(resBody))
			}
		})
	}
}

func TestGetFullURL(t *testing.T) {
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
			requestString: "/" + testHashes[0],
			cfg: config.Config{
				Addr: config.NetAddress{
					Host: "localhost",
					Port: 8080,
				},
				BaseURL: "http://localhost:8080",
			},
			URLs: map[string]string{
				testHashes[0]: testURLS[0],
			},
		},
		{
			name: "test 404",
			expected: expected{
				code:        404,
				expectedURL: "",
			},
			requestString: "/" + testHashes[1],
			cfg: config.Config{
				Addr: config.NetAddress{
					Host: "localhost",
					Port: 8080,
				},
				BaseURL: "http://localhost:8080",
			},
			URLs: map[string]string{
				testHashes[0]: testURLS[0],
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
			h := New(&test.cfg, storage)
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
