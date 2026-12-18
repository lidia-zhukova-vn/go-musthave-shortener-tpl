package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
	"go.uber.org/zap/zaptest/observer"
)

func TestWithLogging(t *testing.T) {
	type expected struct {
		status int
		size   int
		uri    string
		method string
	}
	tests := []struct {
		name     string
		handler  http.Handler
		request  *http.Request
		expected expected
	}{
		{
			name: "test 201 with body",
			handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(http.StatusCreated)
				w.Write([]byte("http://localhost:8080/abc12345"))
			}),
			request: httptest.NewRequest(http.MethodPost, "/", nil),
			expected: expected{
				status: http.StatusCreated,
				size:   len("http://localhost:8080/abc12345"),
				uri:    "/",
				method: http.MethodPost,
			},
		},
		{
			name: "test 307 redirect",
			handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				http.Redirect(w, r, "https://practicum.yandex.ru/", http.StatusTemporaryRedirect)
			}),
			request: httptest.NewRequest(http.MethodGet, "/abc12345", nil),
			expected: expected{
				status: http.StatusTemporaryRedirect,
				size:   len(`<a href="`) + len("https://practicum.yandex.ru/") + len(`">Temporary Redirect</a>.`+"\n\n"),
				uri:    "/abc12345",
				method: http.MethodGet,
			},
		},
		{
			name: "test 404",
			handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				http.NotFound(w, r)
			}),
			request: httptest.NewRequest(http.MethodGet, "/missing1", nil),
			expected: expected{
				status: http.StatusNotFound,
				size:   len("404 page not found\n"),
				uri:    "/missing1",
				method: http.MethodGet,
			},
		},
		{
			name: "test 200 without explicit WriteHeader",
			handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Write([]byte("ok"))
			}),
			request: httptest.NewRequest(http.MethodGet, "/", nil),
			expected: expected{
				status: http.StatusOK,
				size:   len("ok"),
				uri:    "/",
				method: http.MethodGet,
			},
		},
		{
			name: "test uri with query",
			handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(http.StatusOK)
			}),
			request: httptest.NewRequest(http.MethodGet, "/abc12345?foo=bar", nil),
			expected: expected{
				status: http.StatusOK,
				size:   0,
				uri:    "/abc12345?foo=bar",
				method: http.MethodGet,
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			core, logs := observer.New(zap.InfoLevel)
			log := zap.New(core)
			mw := New(log)

			rec := httptest.NewRecorder()
			mw.WithLogging(test.handler).ServeHTTP(rec, test.request)

			// на один запрос одна запись уровня Info
			entries := logs.All()
			require.Len(t, entries, 1, "expected exactly 1 log entry")

			entry := entries[0]
			assert.Equal(t, zap.InfoLevel, entry.Level)

			fields := entry.ContextMap()
			assert.Equal(t, test.expected.uri, fields["uri"])
			assert.Equal(t, test.expected.method, fields["method"])
			assert.Equal(t, int64(test.expected.status), fields["status"])
			assert.Equal(t, int64(test.expected.size), fields["size"])
			assert.Contains(t, fields, "duration")
		})
	}
}
