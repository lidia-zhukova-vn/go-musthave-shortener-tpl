package model

// возможно нужно переименовать, но идей нет
type InputJSON struct {
	FullURL string `json:"fullURL"`
}

type OutputJSON struct {
	ShortURL string `json:"shortURL"`
}
