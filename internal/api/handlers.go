package api

import (
	"context"
	"pet2/db"
	"pet2/internal/models"
	"pet2/internal/utils"
	"time"

	"github.com/gofiber/fiber/v2"
)
//Добавляем новый маркировочный код в базу данных.
func CreateMarkCode(c *fiber.Ctx) error {
	var input struct {
		Code string `json:"code"`
	}
	//Проверка валидности JSON. Если нет — возвращает ошибку 400
	if err := c.BodyParser(&input); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "Неверный JSON")
	}
	//Запись кода в бд mark_codes, со статусом new и текущей датой.
	now := time.Now()
	row := db.DB.QueryRow(context.Background(),
		`INSERT INTO mark_codes (code, status, created_at, updated_at)
		 VALUES ($1, 'new', $2, $2)
		 RETURNING id`, input.Code, now)

	var id int64
	if err := row.Scan(&id); err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}

	return c.JSON(fiber.Map{"id": id})
}
//Возвращает все маркировочные коды из бд.
func GetAllMarkCodes(c *fiber.Ctx) error {
	rows, err := db.DB.Query(context.Background(), `SELECT id, code, status, box_id, created_at, updated_at FROM mark_codes`)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}
	defer rows.Close()

	var codes []models.MarkCode

	for rows.Next() {
		var m models.MarkCode
		err := rows.Scan(&m.ID, &m.Code, &m.Status, &m.BoxID, &m.CreatedAt, &m.UpdatedAt)
		if err != nil {
			return fiber.NewError(fiber.StatusInternalServerError, err.Error())
		}
		codes = append(codes, m)
	}

	return c.JSON(codes)
}

//нужно тут обьединить коды в одну коробку


func GetDataMatrixImage(c *fiber.Ctx) error {
	code := c.Query("code")
	if code == "" {
		return fiber.NewError(fiber.StatusBadRequest, "Параметр code обязателен")
	}

	imgBase64, err := utils.GenerateDataMatrixBase64(code)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}

	return c.JSON(fiber.Map{
		"code":         code,
		"image_base64": imgBase64,
	})
}
