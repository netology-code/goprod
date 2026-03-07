package main

import (
	"encoding/json"
	"io"
	"io/ioutil"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// Тестирует правильное функционирование сокращения URL
func TestHandleShorten_Succeed(t *testing.T) {
	// Готовый валидный JSON
	data := `{"url": "http://example.com"}`
	request := httptest.NewRequest("POST", "/shorten", strings.NewReader(data))
	recorder := httptest.NewRecorder()

	// Обрабатываем запрос
	handleShorten(recorder, request)

	// Проверяем результат
	resp := recorder.Result()
	bodyBytes, _ := ioutil.ReadAll(resp.Body)

	// Парсим JSON-ответ
	var responseData ShortenResponse
	err := json.Unmarshal(bodyBytes, &responseData)
	if err != nil {
		t.Fatalf("Ошибка при распаковке JSON: %v", err)
	}

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("Ожидаемый статус: %d, получено: %d", http.StatusOK, resp.StatusCode)
	}

	if responseData.ShortURL == "" || responseData.OriginalURL != "http://example.com" {
		t.Errorf("Некорректный ответ: %+v", responseData)
	}
}

// Тестирует сценарий, когда тело запроса имеет поврежденный JSON
func TestHandleShorten_BadJSON(t *testing.T) {
	// Поврежденный JSON
	data := "{bad}"
	request := httptest.NewRequest("POST", "/shorten", strings.NewReader(data))
	recorder := httptest.NewRecorder()

	// Обрабатываем запрос
	handleShorten(recorder, request)

	// Проверяем результат
	resp := recorder.Result()

	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("Ожидаемый статус: %d, получено: %d", http.StatusBadRequest, resp.StatusCode)
	}
}

// Тестирует редирект на валидный короткий URL
func TestHandleRedirect_Succeed(t *testing.T) {
	// Сначала сократим URL
	data := `{"url": "http://example.com"}`
	request := httptest.NewRequest("POST", "/shorten", strings.NewReader(data))
	recorder := httptest.NewRecorder()
	handleShorten(recorder, request)

	// Извлекаем ответ
	resp := recorder.Result()
	bodyBytes, _ := io.ReadAll(resp.Body)

	// Распаковываем JSON
	var responseData ShortenResponse
	err := json.Unmarshal(bodyBytes, &responseData)
	if err != nil {
		t.Fatalf("Ошибка при распаковке JSON: %v", err)
	}

	// Формируем запрос на редирект
	redirectReq := httptest.NewRequest("GET", "/"+responseData.ShortURL, nil)
	redirectRecorder := httptest.NewRecorder()
	handleRedirect(redirectRecorder, redirectReq)

	// Проверяем результат
	redirectResp := redirectRecorder.Result()

	if redirectResp.StatusCode != http.StatusFound {
		t.Fatalf("Ожидаемый статус: %d, получено: %d", http.StatusFound, redirectResp.StatusCode)
	}

	location := redirectResp.Header.Get("Location")
	if location != "http://example.com" {
		t.Errorf("Ожидается редирект на 'http://example.com', фактически: '%s'", location)
	}
}

// Тестирует обработку ошибки при получении неверного короткого URL
func TestHandleRedirect_NotFound(t *testing.T) {
	// Несуществующий короткий URL
	request := httptest.NewRequest("GET", "/badshortid", nil)
	recorder := httptest.NewRecorder()

	// Обрабатываем запрос
	handleRedirect(recorder, request)

	// Проверяем результат
	resp := recorder.Result()

	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("Ожидаемый статус: %d, получено: %d", http.StatusNotFound, resp.StatusCode)
	}
}

// Тестирует обработку ошибки, вызванной неверным запросом
func TestHandleShorten_RequestError(t *testing.T) {
	// Эмуляция запроса с пустой ссылкой
	request := httptest.NewRequest("POST", "/shorten", strings.NewReader(`{"url":""}`))
	recorder := httptest.NewRecorder()

	// Обрабатываем запрос
	handleShorten(recorder, request)

	// Проверяем результат
	resp := recorder.Result()

	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("Ожидаемый статус: %d, получено: %d", http.StatusBadRequest, resp.StatusCode)
	}
}
