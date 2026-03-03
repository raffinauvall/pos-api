package models

import "time"

type Order struct {
	ID uint `gorm:"primaryKey" json:"id"`
	Total float64 `json:"total"`
	CreatedAt time.Time `json:"created_at"`

	OrderItems []OrderItems `json:"order_items"`
}