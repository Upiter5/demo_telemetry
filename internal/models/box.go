package models

import "time"

type Box struct {
	ID             int       `json:"id"`
	AggregatedCode string    `json:"aggregated_code"`
	CreatedAt      time.Time `json:"created_at"`
}
