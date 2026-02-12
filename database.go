package main

import (
	"database/sql"
	"fmt"

	_ "github.com/lib/pq"
)

// Глобальная переменная для подключения к БД
var db *sql.DB

// InitDB инициализирует подключение к базе данных
func InitDB() error {
	// TODO: Реализуйте подключение к PostgreSQL
	//
	// Что нужно сделать:
	// 1. Составьте строку подключения используя fmt.Sprintf()
	//    Формат: "host=%s port=%s user=%s password=%s dbname=%s sslmode=disable"
	// 2. Получите параметры из переменных окружения с помощью getEnv()
	// 3. Откройте соединение с sql.Open("postgres", connStr)
	// 4. Проверьте подключение с помощью db.Ping()
	// 5. Обработайте ошибки на каждом шаге
	//
	// Переменные окружения: DB_HOST, DB_PORT, DB_USER, DB_PASSWORD, DB_NAME

	// Получаем параметры из переменных окружения
	host := getEnv("DB_HOST", "")
	port := getEnv("DB_PORT", "")
	user := getEnv("DB_USER", "")
	password := getEnv("DB_PASSWORD", "")
	dbName := getEnv("DB_NAME", "")

	// Составляем строку подключения
	connStr := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=disable", host, port, user, password, dbName)

	// Открываем соединение с базой данных
	var err error
	db, err = sql.Open("postgres", connStr)
	if err != nil {
		return fmt.Errorf("не удалось открыть соединение с базой данных: %w", err)
	}

	// Проверяем подключение
	if err := db.Ping(); err != nil {
		return fmt.Errorf("не удалось проверить подключение к базе данных: %w", err)
	}

	Log(Info, "Подключение к базе данных установлено успешно!")
	return nil
}

// CloseDB закрывает соединение с базой данных
func CloseDB() {
	if db != nil {
		db.Close()
	}
}

// CreateUser создает нового пользователя в базе данных
func CreateUser(email, username, passwordHash string) (*User, error) {
	// TODO: Реализуйте создание пользователя
	// КРИТИЧЕСКИ ВАЖНО: Используйте параметризованный запрос для защиты от SQL-инъекций!
	//
	// Что нужно сделать:
	// 1. Создайте SQL запрос с плейсхолдерами $1, $2, $3
	//    INSERT INTO users (email, username, password_hash) VALUES ($1, $2, $3) RETURNING id, created_at
	// 2. Выполните запрос с db.QueryRow(query, email, username, passwordHash)
	// 3. Считайте результат в переменные user.ID и user.CreatedAt
	// 4. Заполните остальные поля структуры User
	// 5. Обработайте ошибки
	//
	// НИКОГДА не используйте fmt.Sprintf для построения SQL запросов!

	// return nil, fmt.Errorf("not implemented - реализуйте создание пользователя")

	// Параметризованный SQL-запрос для добавления пользователя
	const createUserStmt = `
        INSERT INTO users (email, username, password_hash)
        VALUES ($1, $2, $3)
        RETURNING id, created_at
    `

	// Выполняем запрос с передачей значений через аргументы
	row := db.QueryRow(createUserStmt, email, username, passwordHash)

	// Готовим пустую структуру User для заполнения результатов
	var user User

	// Читаем возвращаемые значения (id и created_at) из базы данных
	err := row.Scan(&user.ID, &user.CreatedAt)
	if err != nil {
		return nil, fmt.Errorf("не удалось сохранить пользователя: %w", err)
	}

	// Устанавливаем остальные поля вручную
	user.Email = email
	user.Username = username

	return &user, nil
}

// GetUserByEmail находит пользователя по email
func GetUserByEmail(email string) (*User, error) {
	// TODO: Реализуйте поиск пользователя по email
	// КРИТИЧЕСКИ ВАЖНО: Используйте параметризованный запрос!
	//
	// Что нужно сделать:
	// 1. Создайте SQL запрос с плейсхолдером $1
	//    SELECT id, email, username, password_hash, created_at FROM users WHERE email = $1
	// 2. Выполните запрос с db.QueryRow(query, email)
	// 3. Считайте все поля в структуру User с помощью Scan()
	// 4. Обработайте случай sql.ErrNoRows (пользователь не найден)
	//
	// Подсказка: используйте sql.ErrNoRows для проверки отсутствия результата

	// Параметризованный SQL-запрос для выбора пользователя по email
	const selectUserStmt = `
        SELECT id, email, username, password_hash, created_at
        FROM users
        WHERE email = $1
    `

	// Выполняем запрос с параметрами
	row := db.QueryRow(selectUserStmt, email)

	// Создаем экземпляр структуры User для сканирования данных
	var user User

	// Читаем данные из строки в структуру User
	err := row.Scan(
		&user.ID,
		&user.Email,
		&user.Username,
		&user.PasswordHash,
		&user.CreatedAt,
	)

	// Проверяем ошибки
	if err != nil {
		if err == sql.ErrNoRows {
			// Специальная ошибка, если пользователь не найден
			return nil, fmt.Errorf("пользователь с таким email не существует")
		}
		// Общая ошибка подключения к базе данных
		return nil, fmt.Errorf("ошибка чтения данных пользователя: %w", err)
	}

	// Всё прошло успешно, возвращаем пользователя
	return &user, nil
}

// GetUserByID находит пользователя по ID
func GetUserByID(userID int) (*User, error) {
	// TODO: Реализуйте поиск пользователя по ID
	// КРИТИЧЕСКИ ВАЖНО: Используйте параметризованный запрос!
	//
	// Что нужно сделать:
	// 1. Создайте SQL запрос для поиска по ID
	// 2. НЕ включайте password_hash в SELECT (он не нужен для профиля)
	// 3. Выполните запрос и обработайте результат
	//
	// Запрос: SELECT id, email, username, created_at FROM users WHERE id = $1

	// Параметризованный SQL-запрос для выборки пользователя по ID
	const selectUserStmt = `
        SELECT id, email, username, created_at
        FROM users
        WHERE id = $1
    `

	// Выполняем запрос с передачей идентификатора пользователя
	row := db.QueryRow(selectUserStmt, userID)

	// Создаем экземпляр структуры User для хранения данных
	var user User

	// Читаем данные из результата запроса в структуру User
	err := row.Scan(
		&user.ID,
		&user.Email,
		&user.Username,
		&user.CreatedAt,
	)

	// Проверяем ошибки
	if err != nil {
		if err == sql.ErrNoRows {
			// Если пользователь не найден, возвращаем специальную ошибку
			return nil, fmt.Errorf("пользователь с таким ID не существует")
		}
		// Иначе возвращаем общую ошибку работы с базой данных
		return nil, fmt.Errorf("ошибка чтения данных пользователя: %w", err)
	}

	// Всё прошло успешно, возвращаем пользователя
	return &user, nil
}

// UserExistsByEmail проверяет, существует ли пользователь с данным email
func UserExistsByEmail(email string) (bool, error) {
	// TODO: Реализуйте проверку существования пользователя
	// КРИТИЧЕСКИ ВАЖНО: Используйте параметризованный запрос!
	//
	// Что нужно сделать:
	// 1. Используйте SQL функцию EXISTS для эффективной проверки
	//    SELECT EXISTS(SELECT 1 FROM users WHERE email = $1)
	// 2. Результат будет булевым значением
	// 3. Считайте результат в переменную типа bool
	//
	// Это эффективнее чем получать полную запись пользователя

	// Параметризованный SQL-запрос для проверки существования пользователя
	const checkUserStmt = `
          SELECT EXISTS(SELECT 1 FROM users WHERE email = $1)
      `

	// Выполняем запрос с передачей email в качестве параметра
	var exists bool
	err := db.QueryRow(checkUserStmt, email).Scan(&exists)
	if err != nil {
		return false, fmt.Errorf("ошибка при проверке существования пользователя: %w", err)
	}

	// Возвращаем результат проверки и nil ошибку
	return exists, nil
}

// GetDB возвращает подключение к базе данных (для тестирования)
func GetDB() *sql.DB {
	return db
}
