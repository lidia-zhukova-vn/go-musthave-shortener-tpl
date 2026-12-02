// sum_test.go
package handlers

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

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
		expectedURL string
	}
	tests := []struct {
		name     string
		URL      string
		expected expected
	}{
		{
			name: "test 201.1",
			URL:  testURLS[0],
			expected: expected{
				code:        201,
				contentType: "text/plain",
				expectedURL: "http://localhost" + port + "/" + testHashes[0],
			},
		},
		{
			name: "test 201.2",
			URL:  testURLS[0],
			expected: expected{
				code:        201,
				contentType: "text/plain",
				expectedURL: "http://localhost" + port + "/" + testHashes[0],
			},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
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
			assert.Equal(t, test.expected.expectedURL, string(resBody))
		})
	}
}

func TestGetFullURL(t *testing.T) {
	URLs = map[string]string{testHashes[0]: testURLS[0]}
	type expected struct {
		code        int
		expectedURL string
	}
	tests := []struct {
		name          string
		expected      expected
		hash          string
		requestString string
	}{
		{
			name: "test 307",
			expected: expected{
				code:        307,
				expectedURL: testURLS[0],
			},
			hash:          testHashes[0],
			requestString: "/" + testHashes[0],
		},
		{
			name: "test 404",
			expected: expected{
				code:        404,
				expectedURL: "",
			},
			hash:          testHashes[1],
			requestString: "/" + testHashes[1],
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			request := httptest.NewRequest(http.MethodGet, test.requestString, nil)
			request.SetPathValue("id", test.hash)
			w := httptest.NewRecorder()
			GetFullURL(w, request)
			res := w.Result()
			assert.Equal(t, test.expected.code, res.StatusCode)
			require.Equal(t, test.expected.expectedURL, w.Header().Get("Location"))
		})
	}
}
