package main

import (
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"net/url"
	"sync"
)

// длина уникального идентификатора
const idLength = 8

type URLShortener struct {
	urls map[string]string
	mu   sync.RWMutex
}

func NewURLShortener() *URLShortener {
	return &URLShortener{
		urls: make(map[string]string),
	}
}

// Shorten создает короткий идентификатор для URL
func (us *URLShortener) Shorten(originalURL string) (string, error) {
	if !isValidURL(originalURL) {
		return "", errors.New("invalid URL")
	}

	// Создать короткий URL, синхронно (чтобы избежать дублей)
	shortID := generateShortID(idLength)
	us.mu.Lock()
	defer us.mu.Unlock()

	_, exists := us.urls[shortID]
	for exists {
		shortID = generateShortID(idLength)
		exists = us.urls[shortID] != ""
	}

	us.urls[shortID] = originalURL
	return shortID, nil
}

// Получение оригинальогой URL по короткому ID
func (us *URLShortener) GetOriginal(shortID string) (string, error) {
	us.mu.RLock()
	defer us.mu.RUnlock()

	originalURL, ok := us.urls[shortID]
	if !ok {
		return "", fmt.Errorf("no such URL with ID '%s'", shortID)
	}
	return originalURL, nil
}

// Генерация случайного короткого идентификатора
func generateShortID(length int) string {
	b := make([]byte, length)
	rand.Read(b)
	return base64.RawURLEncoding.EncodeToString(b)[:length]
}

// Проверка корректности URL
func isValidURL(str string) bool {
	u, err := url.ParseRequestURI(str)
	return err == nil && u.Scheme != "" && u.Host != ""
}
