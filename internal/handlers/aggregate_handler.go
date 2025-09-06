package handlers

import (
	"pet2/internal/services"

	"github.com/gofiber/fiber/v2"
	"github.com/jackc/pgx/v5/pgxpool"
)

type AggregateRequest struct {
	CodeIDs []int `json:"code_ids"`
}

func AggregateHandler(db *pgxpool.Pool) fiber.Handler {
	return func(c *fiber.Ctx) error {
		req := new(AggregateRequest)
		if err := c.BodyParser(req); err != nil {
			return fiber.NewError(fiber.StatusBadRequest, "Невалидный JSON")
		}
		//Проверка на пустой список
		if len(req.CodeIDs) == 0 {
			return fiber.NewError(fiber.StatusBadRequest, "Нужно указать хотя бы один ID кода")
		}

		box, err := services.AggregateCodesIntoBox(db, req.CodeIDs)
		if err != nil {
			return fiber.NewError(fiber.StatusInternalServerError, "Ошибка агрегации: "+err.Error())
		}

		return c.JSON(box)
	}
}
