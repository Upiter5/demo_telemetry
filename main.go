package main

import (
	"log"
	"os"

	"github.com/gofiber/fiber/v2"
	"github.com/joho/godotenv"

	"pet2/db"
	"pet2/internal/api"
)

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Fatal("❌ Не удалось загрузить .env файл")
	}

	db.InitDB()

	app := fiber.New()

	api.SetupRoutes(app)

	port := os.Getenv("PORT")
	if port == "" {
		port = "3000"
	}

	log.Fatal(app.Listen(":" + port))
}
