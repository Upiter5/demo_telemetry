package api

import (
	"pet2/db"
	"pet2/internal/handlers"

	"github.com/gofiber/fiber/v2"
)

func SetupRoutes(app *fiber.App) {
	database := db.GetDB() // *pgxpool.Pool

	app.Get("/", func(c *fiber.Ctx) error {
		return c.SendString("🎯 Сервер маркировки работает")
	})

	app.Get("/mark-codes", GetAllMarkCodes)
	app.Post("/mark-codes", CreateMarkCode)
	app.Get("/datamatrix", GetDataMatrixImage)

	app.Post("/aggregate", handlers.AggregateHandler(database))

	//app.Post("/import-from-1c", handlers.ImportCodesFrom1CHandler(database))

}
