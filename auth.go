package main

import (
	"fmt"
	"os"
	"regexp"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

var jwtSecret []byte

// InitAuth инициализирует секретный ключ для JWT
func InitAuth() {
	jwtSecret = []byte(os.Getenv("JWT_SECRET"))
	if len(jwtSecret) < 32 {
		panic("JWT_SECRET must be at least 32 characters long")
	}
	fmt.Println(string(jwtSecret))
}

// HashPassword хеширует пароль с использованием bcrypt
func HashPassword(password string) (string, error) {
	// TODO: Реализуйте хеширование пароля
	//
	// Что нужно сделать:
	// 1. Импортируйте "golang.org/x/crypto/bcrypt"
	// 2. Используйте bcrypt.GenerateFromPassword()
	// 3. Передайте []byte(password) и bcrypt.DefaultCost
	// 4. Обработайте ошибку и верните результат как string
	//
	// Документация: https://pkg.go.dev/golang.org/x/crypto/bcrypt#GenerateFromPassword

	bytes, err := bcrypt.GenerateFromPassword([]byte(password), 14)
	if err != nil {
		return "", fmt.Errorf("Ошибка при хешировании пароля: %w", err)
	}
	return string(bytes), err
}

// CheckPassword проверяет пароль против хеша
func CheckPassword(password, hash string) bool {
	// TODO: Реализуйте проверку пароля
	//
	// Что нужно сделать:
	// 1. Используйте bcrypt.CompareHashAndPassword()
	// 2. Передайте []byte(hash) и []byte(password)
	// 3. Верните true если ошибки нет, false если есть
	//
	// Документация: https://pkg.go.dev/golang.org/x/crypto/bcrypt#CompareHashAndPassword

	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	return err == nil
}

// GenerateToken создает JWT токен для пользователя
func GenerateToken(user User) (string, error) {
	// TODO: Реализуйте генерацию JWT токена
	//
	// Что нужно сделать:
	// 1. Импортируйте "time" и "github.com/golang-jwt/jwt/v5"
	// 2. Создайте Claims структуру с данными пользователя
	//    - Заполните UserID, Email, Username
	//    - Установите ExpiresAt на 24 часа вперед: jwt.NewNumericDate(time.Now().Add(24 * time.Hour))
	//    - Установите IssuedAt на текущее время: jwt.NewNumericDate(time.Now())
	// 3. Создайте токен с помощью jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	// 4. Подпишите токен с помощью token.SignedString(jwtSecret)
	//
	// Документация: https://pkg.go.dev/github.com/golang-jwt/jwt/v5

	// Структура Claims для токена
	claims := Claims{}
	claims.UserID = user.ID
	claims.Email = user.Email
	claims.Username = user.Username
	claims.ExpiresAt = jwt.NewNumericDate(time.Now().Add(24 * time.Hour)) // Срок действия токена 24 часа
	claims.IssuedAt = jwt.NewNumericDate(time.Now())                      // Текущее время выдачи токена

	// Создаем токен с алгоритмом HS256
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	// Подписываем токен секретной фразой
	signedToken, err := token.SignedString([]byte(jwtSecret))
	if err != nil {
		return "", fmt.Errorf("ошибка при создании токена: %w", err)
	}

	return signedToken, nil
}

// ValidateToken проверяет и парсит JWT токен
func ValidateToken(tokenString string) (*Claims, error) {
	// TODO: Реализуйте валидацию JWT токена
	//
	// Что нужно сделать:
	// 1. Создайте пустую структуру claims := &Claims{}
	// 2. Используйте jwt.ParseWithClaims() для парсинга токена
	// 3. В keyFunc проверьте, что алгоритм подписи HMAC (*jwt.SigningMethodHMAC)
	// 4. Верните jwtSecret как ключ для проверки подписи
	// 5. Проверьте, что токен валиден (token.Valid)
	// 6. Верните claims и ошибку
	//
	// Подсказка: keyFunc - это функция func(token *jwt.Token) (interface{}, error)

	// Создаем пустую структуру для приема данных из токена
	claims := &Claims{}

	// Функция для предоставления ключа (используется алгоритм HMAC)
	keyFunc := func(token *jwt.Token) (interface{}, error) {
		// Проверяем, что алгоритм соответствует ожидаемому (HMAC)
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("Неожиданный алгоритм подписи")
		}
		return []byte(jwtSecret), nil
	}

	// Распаковка токена
	token, err := jwt.ParseWithClaims(tokenString, claims, keyFunc)
	if err != nil {
		return nil, fmt.Errorf("недействительный токен: %w", err)
	}

	// Проверка, что токен действителен
	if !token.Valid {
		return nil, fmt.Errorf("токен недействителен")
	}

	return claims, nil
}

// ValidatePassword проверяет требования к паролю
func ValidatePassword(password string) error {

	// TODO: Добавьте дополнительные проверки если необходимо
	// Идеи для улучшения:
	// - проверка наличия цифр
	// - проверка наличия заглавных букв
	// - проверка наличие специальных символов

	// Критерий №1: минимальная длина 8 символов
	if len(password) < 8 {
		return fmt.Errorf("Пароль должен быть минимум 8 символов")
	}

	// Критерий №2: наличие цифры
	hasDigitRegex := regexp.MustCompile(`\d`)
	if !hasDigitRegex.MatchString(password) {
		return fmt.Errorf("Пароль должен содержать хотя бы одну цифру")
	}

	// Критерий №3: наличие заглавной буквы
	hasUpperCaseRegex := regexp.MustCompile(`[A-Z]`)
	if !hasUpperCaseRegex.MatchString(password) {
		return fmt.Errorf("Пароль должен содержать хотя бы одну заглавную букву")
	}

	// Критерий №4: наличие специального символа
	hasSpecialCharRegex := regexp.MustCompile(`[@#$%!^*()-_+=$$$${}\\|;:'"<>,./?]`)
	if !hasSpecialCharRegex.MatchString(password) {
		return fmt.Errorf("Пароль должен содержать хотя бы один специальный символ")
	}

	// Если все условия пройдены, пароль считается надежным
	return nil
}

// ValidateEmail проверяет формат email (базовая проверка)
func ValidateEmail(email string) error {

	// TODO: Добавьте более строгую валидацию email если необходимо
	// Можно использовать regexp.MatchString() для проверки формата

	// Базовая проверка: не пустое значение
	if email == "" {
		return fmt.Errorf("Поле email обязательно для заполнения")
	}

	// Расширенная проверка: регулярное выражение для формата email
	re := regexp.MustCompile(`^[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}$`)
	if !re.MatchString(email) {
		return fmt.Errorf("Адрес email некорректен")
	}

	// Если обе проверки пройдены, считаем email валидным
	return nil
}
