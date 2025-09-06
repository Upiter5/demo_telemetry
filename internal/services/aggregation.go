package services

import (
	"context"
	"fmt"
	"pet2/internal/models"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

func AggregateCodesIntoBox(db *pgxpool.Pool, codeIDs []int) (*models.Box, error) {
	ctx := context.Background()
	//Генерирует уникальный код коробки (через UUID).
	aggregatedCode := uuid.New().String()

	var boxID int
	var createdAt time.Time
	err := db.QueryRow(ctx, `
	INSERT INTO boxes (aggregated_code) 
	VALUES ($1) RETURNING id, created_at
`, aggregatedCode).Scan(&boxID, &createdAt)
	if err != nil {
		return nil, fmt.Errorf("не удалось создать коробку: %w", err)
	}
	//Обновляет статус кодов в mark_codes, устанавливая им box_id равным ID созданной коробки.Привязка кодов к коробке
	for _, codeID := range codeIDs {
		_, err := db.Exec(ctx, `
			UPDATE mark_codes 
			SET box_id = $1 
			WHERE id = $2
		`, boxID, codeID)
		if err != nil {
			return nil, fmt.Errorf("не удалось обновить код %d: %w", codeID, err) //fmt.Printf??
		}
	}

	return &models.Box{
		ID:             boxID,
		AggregatedCode: aggregatedCode,
		CreatedAt:      createdAt,
	}, nil

}
