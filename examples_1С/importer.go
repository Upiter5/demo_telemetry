//go:build ignore
// +build ignore

package services

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/jackc/pgx/v5/pgxpool"
)

func FetchCodesFrom1C(db *pgxpool.Pool, url string) error {
	resp, err := http.Get(url)
	if err != nil {
		return fmt.Errorf("ошибка при обращении к 1С: %w", err)
	}
	defer resp.Body.Close()

	var codes []string
	if err := json.NewDecoder(resp.Body).Decode(&codes); err != nil {
		return fmt.Errorf("не удалось декодировать ответ 1С: %w", err)
	}

	ctx := context.Background()
	for _, code := range codes {
		_, err := db.Exec(ctx, `INSERT INTO mark_codes (code) VALUES ($1)`, code)
		if err != nil {
			return fmt.Errorf("ошибка при сохранении кода %s: %w", code, err)
		}
	}

	return nil
}
