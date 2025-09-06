package db

import (
	"context"
	"log"
	"os"

	"github.com/jackc/pgx/v5/pgxpool"
)

var DB *pgxpool.Pool

func InitDB() {
	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		log.Fatal("Не задана переменная окружения DATABASE_URL") //использовать только в мейн ? //fmt.Println
	}

	var err error
	DB, err = pgxpool.New(context.Background(), dbURL)
	if err != nil {
		log.Fatalf("❌ Не удалось подключиться к БД: %v", err)
	}

	err = DB.Ping(context.Background())
	if err != nil {
		log.Fatalf("❌ БД недоступна: %v", err)
	}

	log.Println("✅ PostgreSQL подключена")
}

func GetDB() *pgxpool.Pool {
	return DB
}
