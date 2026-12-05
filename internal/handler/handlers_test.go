// sum_test.go
package handlers

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"
	config "github.com/lidia-zhukova-vn/go-musthave-shortener-tpl.git/internal/config"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var testURLS = []string{
	"https://practicum.yandex.ru/",
	"https://github.com/",
}

var testHashes = []string{
	generateHash(testURLS[0]),
	generateHash(testURLS[1]),
}

func TestAddNewShortURL(t *testing.T) {
	type expected struct {
		code        int
		contentType string
		expectedId  string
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
				code:        201,
				contentType: "text/plain",
				expectedId:  testHashes[0],
			},
			cfg: config.Config{
				Addr: config.NetAddress{
					Host: "http://localhost",
					Port: 8080,
				},
				BaseURL: "http://localhost:8080",
			},
		},
		{
			name: "test 201.2",
			URL:  testURLS[0],
			expected: expected{
				code:        201,
				contentType: "text/plain",
				expectedId:  testHashes[0],
			},
			cfg: config.Config{
				Addr: config.NetAddress{
					Host: "http://localhost",
					Port: 8080,
				},
				BaseURL: "http://localhost:8080",
			},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			config.Cfg = &test.cfg
			request := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(test.URL))
			w := httptest.NewRecorder()
			AddNewShortURL(w, request)

			res := w.Result()
			// проверяем код ответа
			assert.Equal(t, test.expected.code, res.StatusCode)
			assert.Equal(t, test.expected.contentType, res.Header.Get("Content-Type"))
			// получаем и проверяем тело запроса
			resBody, err := io.ReadAll(res.Body)
			require.NoError(t, err)
			// defer res.Body.Close()
			err = res.Body.Close()
			require.NoError(t, err)
			assert.Equal(t, test.cfg.BaseURL+"/"+test.expected.expectedId, string(resBody))
		})
	}
}

func TestGetFullURL(t *testing.T) {
	URLs = map[string]string{testHashes[0]: testURLS[0]}

	r := chi.NewRouter()
	r.Get("/{id}", GetFullURL)

	type expected struct {
		code        int
		expectedURL string
	}
	tests := []struct {
		name          string
		expected      expected
		requestString string
		cfg           config.Config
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
					Host: "http://localhost",
					Port: 8080,
				},
				BaseURL: "http://localhost:8080",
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
					Host: "http://localhost",
					Port: 8080,
				},
				BaseURL: "http://localhost:8080",
			},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			config.Cfg = &test.cfg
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
