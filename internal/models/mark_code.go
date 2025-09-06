package models

import "time"

type MarkCode struct {
	ID        int64     `json:"id"`
	Code      string    `json:"code"`       // сам код маркировки (data-matrix)
	Status    string    `json:"status"`     // например: "new", "printed", "scanned"
	BoxID     *int64    `json:"box_id"`     // если код уже входит в коробку
	CreatedAt time.Time `json:"created_at"` // время создания
	UpdatedAt time.Time `json:"updated_at"` // время последнего обновления
}
