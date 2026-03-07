package main

import (
	"encoding/json"
	"log"
	"net/http"
)

// Структура данных для ответа обработчика ссылок
type ShortenResponse struct {
	ShortURL    string `json:"short_url"`
	OriginalURL string `json:"original_url"`
}

var shortener = NewURLShortener()

// Хэндлер для обработчика ссылок
func handleShorten(w http.ResponseWriter, r *http.Request) {
	var data struct {
		URL string `json:"url"`
	}
	// Попытка прочитать json
	err := json.NewDecoder(r.Body).Decode(&data)
	if err != nil || data.URL == "" {
		http.Error(w, "Ошибочное тело запроса", http.StatusBadRequest)
		return
	}
	// Попытка "обрезать" ссылку
	shortID, err := shortener.Shorten(data.URL)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	// Формируем ответ в соответствии со структурой данных
	response := ShortenResponse{
		ShortURL:    shortID,
		OriginalURL: data.URL,
	}
	json.NewEncoder(w).Encode(response)
}

// Хэндлер переадресации с видимого короткого URL на оригинальный
func handleRedirect(w http.ResponseWriter, r *http.Request) {
	shortID := r.URL.Path[len("/"):]
	// Попытка соспоставить URL'ы
	originalURL, err := shortener.GetOriginal(shortID)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	http.Redirect(w, r, originalURL, http.StatusFound)
}

func main() {
	http.HandleFunc("/shorten", handleShorten)
	http.HandleFunc("/", handleRedirect)
	log.Fatal(http.ListenAndServe(":8080", nil))
}
