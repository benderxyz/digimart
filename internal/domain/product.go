package domain

import (
	"time"
)

type Product struct {
	ID          int64     `json:"id"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	Price       float64   `json:"price"`
	Category    string    `json:"category"`
	AuthorID    int64     `json:"author_id"`
	FileURL     string    `json:"file_url"`
	IsActive    bool      `json:"is_active"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type ProductFilter struct {
	Category string
	MinPrice float64
	MaxPrice float64
	IsActive *bool
	Limit    int
	Offset   int
}
