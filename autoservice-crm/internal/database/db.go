package database

import (
	"context"
	"fmt"
	"os"

	"github.com/jackc/pgx/v5/pgxpool"
)

var Pool *pgxpool.Pool

func ConnectDB() error {
	dbUrl := os.Getenv("DATABASE_URL")
	if dbUrl == "" {
		return fmt.Errorf("DATABASE_URL не знайдено у файлі .env")
	}

	config, err := pgxpool.ParseConfig(dbUrl)
	if err != nil {
		return fmt.Errorf("помилка парсингу конфігурації: %v", err)
	}

	// Створюємо пул з'єднань
	pool, err := pgxpool.NewWithConfig(context.Background(), config)
	if err != nil {
		return fmt.Errorf("не вдалося підключитися до БД: %v", err)
	}

	// Перевіряємо, чи БД дійсно відповідає
	if err := pool.Ping(context.Background()); err != nil {
		return fmt.Errorf("база даних не відповідає на ping: %v", err)
	}

	Pool = pool
	fmt.Println("Успішне підключення до PostgreSQL!")
	return nil
}