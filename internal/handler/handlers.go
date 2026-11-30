package handlers

import (
	"fmt"
	"io"
	"math/rand"
	"net/http"
	//"honnef.co/go/tools/analysis/facts/generated"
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
		fmt.Println("проблема с телом post")
		w.WriteHeader(http.StatusBadRequest)
	}
	fullURL := string(body)
	println(fullURL)
	id, shortURL := generateNewShortURL()
	for _, ok := URLs[id]; ok; {
		id, shortURL = generateNewShortURL()
	}
	URLs[id] = fullURL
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

func generateNewShortURL() (string, string) {
	id := generateString()
	shortURL := "http://localhost" + port + "/" + id
	return id, shortURL
}

func generateString() string {
	b := make([]byte, shortURLLength)
	for i := range b {
		b[i] = charset[rand.Intn(lenCharset)]
		// b[i] = charset[seededRand.Intn(len(charset))]
	}
	return string(b)
}
