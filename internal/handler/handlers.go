package handlers

import (
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"io"
	"net/http"
)

const port = `:8080`

var URLs = make(map[string]string)

const (
	charset = "abcdefghijklmnopqrstuvwxyz" +
		"ABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	lenCharset     = len(charset)
	shortURLLength = 8
)

func AddNewShortURL(w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()
	body, err := io.ReadAll(r.Body)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	fullURL := string(body)
	println(fullURL)
	id, shortURL := generateNewShortURL(fullURL)
	if found, ok := URLs[id]; !ok {
		URLs[id] = fullURL
	} else if found != fullURL {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/plain")
	w.WriteHeader(http.StatusCreated)
	w.Write([]byte(shortURL))
}

func GetFullURL(w http.ResponseWriter, r *http.Request) {
	shortURL := r.PathValue("id")
	fmt.Println(shortURL)
	fmt.Println(URLs)
	fullURL, ok := URLs[shortURL]
	if !ok {
		http.NotFound(w, r)
		return
	}
	fmt.Println(fullURL)
	http.Redirect(w, r, fullURL, http.StatusTemporaryRedirect)
}

func generateNewShortURL(fullURL string) (string, string) {
	id := generateHash(fullURL)
	shortURL := "http://localhost" + port + "/" + id
	return id, shortURL
}

func generateHash(fullURL string) string {
	hash := sha256.Sum256([]byte(fullURL))
	return base64.RawURLEncoding.EncodeToString(hash[:])[:shortURLLength]
	/* b := make([]byte, shortURLLength)
	for i := range b {
		b[i] = charset[rand.Intn(lenCharset)]
	}
	return string(b) */
}
