package model

// возможно нужно переименовать, но идей нет
type InputJSON struct {
	FullURL string `json:"url"`
}

type OutputJSON struct {
	ShortURL string `json:"result"`
}
