//go:build ignore
// +build ignore

package handlers

import (
	"net/http"
	"pet2/internal/services"

	"github.com/jackc/pgx/v5/pgxpool"
)

func ImportCodesFrom1CHandler(db *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		url := "http://1c.local/api/mark_codes" // <-- реальный адрес

		if err := services.FetchCodesFrom1C(db, url); err != nil {
			http.Error(w, "Ошибка при импорте: "+err.Error(), http.StatusInternalServerError)
			return
		}

		w.WriteHeader(http.StatusOK)
		w.Write([]byte("Коды успешно загружены из 1С"))
	}
}

//для проверки
//curl -X POST http://localhost:3000/aggregate -H "Content-Type: application/json" -d "{\"code_ids\":[1,2,3]}
