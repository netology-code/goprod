package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
)

// RegisterHandler обрабатывает регистрацию нового пользователя
func RegisterHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Метод недоступен", http.StatusMethodNotAllowed)
		return
	}

	// TODO: Реализуйте регистрацию пользователя
	//
	// Пошаговый план:
	// 1. Распарсите JSON из тела запроса в структуру RegisterRequest
	// 2. Проведите валидацию данных (email, username, password)
	// 3. Проверьте, что пользователь с таким email не существует
	// 4. Захешируйте пароль с помощью функции HashPassword()
	// 5. Создайте пользователя в БД с помощью CreateUser()
	// 6. Сгенерируйте JWT токен с помощью GenerateToken()
	// 7. Верните ответ с токеном и данными пользователя
	//
	// Подсказки:
	// - Используйте json.NewDecoder(r.Body).Decode() для парсинга JSON
	// - Проверьте что все обязательные поля заполнены
	// - При ошибках возвращайте соответствующие HTTP статусы
	// - 400 для невалидных данных, 409 для дубликатов, 500 для внутренних ошибок
	// - Не забудьте установить Content-Type: application/json для ответа

	// Шаг 1: Распарсиваем тело запроса в структуру RegisterRequest
	var request RegisterRequest
	err := parseJSONRequest(r, &request)
	if err != nil {
		sendErrorResponse(w, err.Error(), http.StatusBadRequest)
		Log(Debug, "некорректный JSON, ошибка: %v", err.Error())
		return
	}

	// Шаг 2: Валидация обязательных полей
	if request.Email == "" || request.Username == "" || request.Password == "" {
		sendErrorResponse(w, "Все поля обязательны для заполнения", http.StatusBadRequest)
		Log(Debug, "Все поля обязательны для заполнения")
		return
	}

	// Шаг 3: Проверка формата email и пароля
	if err := ValidateEmail(request.Email); err != nil {
		sendErrorResponse(w, err.Error(), http.StatusBadRequest)
		Log(Debug, "Ошибка валидации почтового адреса %v", err.Error())
		return
	}
	if err := ValidatePassword(request.Password); err != nil {
		sendErrorResponse(w, err.Error(), http.StatusBadRequest)
		Log(Debug, "Ошибка валидации пароля %v", err.Error())
		return
	}

	// Шаг 4: Проверка уникальности email
	exists, err := UserExistsByEmail(request.Email)
	if err != nil {
		sendErrorResponse(w, err.Error(), http.StatusInternalServerError)
		Log(Debug, "Ошибка при проверке почтового адреса %v", err.Error())
		return
	}
	if exists {
		sendErrorResponse(w, fmt.Sprintf("Пользователь с указанным почтовым адресом (%s) уже существует", request.Email), http.StatusConflict)
		Log(Debug, "Пользователь с указанным почтовым адресом (%s) уже существует", request.Email)
		return
	}

	// Шаг 6. Проверка пароля на удовлетворение политик безопасности
	err = ValidatePassword(request.Password)
	if err != nil {
		sendErrorResponse(w, err.Error(), http.StatusBadRequest)
		Log(Debug, "Несоответствие требованиям безопасности %v", err.Error())
		return
	}

	// Шаг 7: Попытка хешировать пароль
	hashedPassword, err := HashPassword(request.Password)
	if err != nil {
		sendErrorResponse(w, "Ошибка хеширования пароля", http.StatusInternalServerError)
		Log(Error, "Ошибка хеширования пароля")
		return
	}

	// Шаг 8: Попытка добавить пользователя в БД
	user, err := CreateUser(request.Email, request.Username, hashedPassword)
	if err != nil {
		sendErrorResponse(w, err.Error(), http.StatusInternalServerError)
		Log(Error, "Ошибка при добавлении пользователя %v", err.Error())
		return
	}

	// Шаг 9: Генерируем JWT токен
	token, err := GenerateToken(*user)
	if err != nil {
		sendErrorResponse(w, err.Error(), http.StatusInternalServerError)
		Log(Error, "Ошибка при генерации токена %v", err.Error())
		return
	}

	// Шаг 10: Формируем ответ
	response := map[string]interface{}{
		"token":    token,
		"userId":   user.ID,
		"email":    user.Email,
		"username": user.Username,
	}

	// Шаг 11. Отправляем ответ
	sendJSONResponse(w, response, http.StatusCreated)
}

// LoginHandler обрабатывает вход пользователя
func LoginHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// TODO: Реализуйте авторизацию пользователя
	//
	// Пошаговый план:
	// 1. Распарсите JSON из тела запроса в структуру LoginRequest
	// 2. Проведите базовую валидацию (email и password не пустые)
	// 3. Найдите пользователя по email с помощью GetUserByEmail()
	// 4. Проверьте пароль с помощью CheckPassword()
	// 5. Сгенерируйте JWT токен с помощью GenerateToken()
	// 6. Верните ответ с токеном и данными пользователя
	//
	// Важные моменты безопасности:
	// - При неверном email или пароле возвращайте одинаковое сообщение
	//   "Invalid email or password" чтобы не раскрывать существование email
	// - Используйте HTTP статус 401 для неверных учетных данных
	// - Не возвращайте password_hash в ответе

	// Шаг 1: Распарсиваем тело запроса в структуру LoginRequest
	var request LoginRequest
	err := parseJSONRequest(r, &request)
	if err != nil {
		sendErrorResponse(w, err.Error(), http.StatusBadRequest)
		Log(Debug, "Некорректный JSON, ошибка: %v", err.Error())
		return
	}

	// Шаг 2: Валидация обязательных полей
	if request.Email == "" || request.Password == "" {
		sendErrorResponse(w, "Все поля обязательны для заполнения", http.StatusBadRequest)
		Log(Debug, "Все поля обязательны для заполнения")
		return
	}

	// Шаг 3: Проверка формата email
	if err := ValidateEmail(request.Email); err != nil {
		sendErrorResponse(w, err.Error(), http.StatusBadRequest)
		Log(Debug, "Ошибка валидации почтового адреса %v", err.Error())
		return
	}

	// Шаг 4: Поиск пользователя по email
	user, err := GetUserByEmail(request.Email)
	if err != nil {
		sendErrorResponse(w, "Неправильно введен почтовый адрес или пароль", http.StatusUnauthorized)
		Log(Info, "Пользователь с e-mail %s не найден", request.Email)
		return
	}

	// Шаг 5: Проверка пароля
	if !CheckPassword(request.Password, user.PasswordHash) {
		sendErrorResponse(w, "Неправильно введен почтовый адрес или пароль", http.StatusUnauthorized)
		Log(Info, "Неверный пароль для e-mail %s", request.Email)
		return
	}

	// Шаг 6: Генерация JWT токена
	token, err := GenerateToken(*user)
	if err != nil {
		sendErrorResponse(w, err.Error(), http.StatusInternalServerError)
		Log(Error, "Ошибка при генерации токена %v", err.Error())
		return
	}

	// Шаг 7. Отправляем ответ
	sendJSONResponse(w, token, http.StatusOK)
}

// ProfileHandler возвращает профиль текущего пользователя
func ProfileHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Метод недоступен", http.StatusMethodNotAllowed)
		return
	}

	// TODO: Реализуйте получение профиля пользователя
	//
	// Пошаговый план:
	// 1. Получите ID пользователя из контекста с помощью GetUserIDFromContext()
	// 2. Загрузите данные пользователя из БД с помощью GetUserByID()
	// 3. Верните данные пользователя в JSON формате
	//
	// Примечания:
	// - Этот обработчик вызывается только после AuthMiddleware
	// - Контекст уже должен содержать userID
	// - Если пользователь не найден - верните 404
	// - Не включайте password_hash в ответ

	// Шаг 1: Получаем ID пользователя из контекста
	userID, ok := GetUserIDFromContext(r)
	if !ok {
		sendErrorResponse(w, "Пользователь не определен", http.StatusInternalServerError)
		return
	}

	// Шаг 2: Загружаем данные пользователя из БД
	user, err := GetUserByID(userID)
	if err != nil {
		Log(Info, "Ошибка БД %v", err.Error())
		sendErrorResponse(w, "Внутренняя ошибка БД", http.StatusInternalServerError)
		return
	}

	// Шаг 3: Формируем ответ
	response := map[string]interface{}{
		"userId":   user.ID,
		"email":    user.Email,
		"username": user.Username,
	}

	// Шаг 4. Отправляем данные
	sendJSONResponse(w, response, http.StatusOK)
}

// HealthHandler проверяет состояние сервиса
func HealthHandler(w http.ResponseWriter, r *http.Request) {
	// Проверяем подключение к БД
	if db != nil {
		if err := db.Ping(); err != nil {
			http.Error(w, "Ошибка соединения с БД", http.StatusServiceUnavailable)
			return
		}
	}

	// Возвращаем статус OK
	w.Header().Set("Content-Type", "application/json")
	response := map[string]string{
		"status":  "ok",
		"message": "Service is running",
	}
	json.NewEncoder(w).Encode(response)
}

// sendJSONResponse отправляет JSON ответ (вспомогательная функция)
func sendJSONResponse(w http.ResponseWriter, data interface{}, statusCode int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	if err := json.NewEncoder(w).Encode(data); err != nil {
		log.Printf("Error encoding JSON response: %v", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
	}
}

// sendErrorResponse отправляет JSON ответ с ошибкой (вспомогательная функция)
func sendErrorResponse(w http.ResponseWriter, message string, statusCode int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	response := map[string]string{"error": message}
	json.NewEncoder(w).Encode(response)
}

// parseJSONRequest парсит JSON из тела запроса (вспомогательная функция)
func parseJSONRequest(r *http.Request, v interface{}) error {
	if r.Body == nil {
		return fmt.Errorf("request body is empty")
	}
	defer r.Body.Close()

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields() // Строгая проверка полей

	return decoder.Decode(v)
}
