package handlers

import (
	"fmt"
	"io"
	"math/rand"
	"net/http"
	//"honnef.co/go/tools/analysis/facts/generated"
)

const port = `:8080`

var urls = make(map[string]string)
var seededRand *rand.Rand = rand.New(
	rand.NewSource(21))

const (
	charset = "abcdefghijklmnopqrstuvwxyz" +
		"ABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	lenCharset     = len(charset)
	shortUrlLength = 8
)

func AddNewShortUrl(w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()
	body, err := io.ReadAll(r.Body)
	if err != nil {
		fmt.Println("проблема с телом post")
	}
	fullUrl := string(body)
	println(fullUrl)
	id, shortUrl := generateNewShortUrl()
	for _, ok := urls[id]; ok; {
		id, shortUrl = generateNewShortUrl()
	}
	urls[shortUrl] = fullUrl
	w.WriteHeader(http.StatusCreated)
	w.Write([]byte(shortUrl))
}

func GetFullUrl(w http.ResponseWriter, r *http.Request) {
	shortUrl := r.PathValue("id")
	fmt.Println(shortUrl)
	fullUrl, ok := urls[shortUrl]
	if !ok {
		http.NotFound(w, r)
		return
	}
	fmt.Println(fullUrl)
	http.Redirect(w, r, fullUrl, http.StatusTemporaryRedirect)
}

func generateNewShortUrl() (string, string) {
	id := generateString()
	shortUrl := "http://localhost" + port + "/" + id
	return id, shortUrl
}

func generateString() string {
	b := make([]byte, shortUrlLength)
	for i := range b {
		b[i] = charset[rand.Intn(lenCharset)]
		// b[i] = charset[seededRand.Intn(len(charset))]
	}
	return string(b)
}
