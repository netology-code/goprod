package main

import (
	"context"
	"fmt"
	"net/http"
	"strings"
)

// AuthMiddleware проверяет JWT токен и устанавливает контекст пользователя
func AuthMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// TODO: Реализуйте проверку JWT токена
		//
		// Что нужно сделать:
		// 1. Импортируйте "context" и "strings"
		// 2. Получите заголовок Authorization из запроса
		// 3. Проверьте, что заголовок не пустой
		// 4. Проверьте формат "Bearer <token>" и извлеките токен
		// 5. Валидируйте токен с помощью ValidateToken() из auth.go
		// 6. Добавьте данные пользователя в контекст запроса
		// 7. Передайте управление следующему обработчику
		//
		// Если токен невалиден - верните 401 Unauthorized
		// Если токен отсутствует - верните 401 Unauthorized
		//
		// Используйте:
		// - r.Header.Get("Authorization")
		// - strings.TrimPrefix(authHeader, "Bearer ")
		// - context.WithValue(r.Context(), "userID", claims.UserID)
		// - next.ServeHTTP(w, r.WithContext(ctx))

		// Получаем заголовок Authorization из запроса
		authHeader := r.Header.Get("Authorization")
		if authHeader == "" {
			http.Error(w, "Authorization header missing", http.StatusUnauthorized)
			Log(Debug, "Authorization header missing")
			return
		}
		// Проверяем формат "Bearer <token>"
		const bearerPrefix = "Bearer "
		if !strings.HasPrefix(authHeader, bearerPrefix) {
			http.Error(w, "Invalid authorization header format", http.StatusUnauthorized)
			Log(Debug, "Invalid authorization header format")
			return
		}
		authHeader = strings.TrimPrefix(authHeader, bearerPrefix)
		// Валидируем токен
		claims, err := ValidateToken(authHeader)
		if err != nil {
			fmt.Printf("Error: %v", err)
			http.Error(w, fmt.Sprintf("Invalid token: %v", err), http.StatusUnauthorized)
			Log(Info, "Invalid token: %v", err)
			return
		}
		// Добавляем данные пользователя в контекст запроса
		ctx := context.WithValue(r.Context(), "userID", claims.UserID)
		next.ServeHTTP(w, r.WithContext(ctx))
		Log(Debug, "Token valid, set context for userID - %d", claims.UserID)
	}
}

// GetUserIDFromContext извлекает ID пользователя из контекста
func GetUserIDFromContext(r *http.Request) (int, bool) {
	// TODO: Реализуйте извлечение userID из контекста
	//
	// Что нужно сделать:
	// 1. Используйте r.Context().Value("userID")
	// 2. Проведите type assertion к int
	// 3. Верните значение и булевый флаг успешности
	//
	userID, ok := r.Context().Value("userID").(int)
	return userID, ok
}
