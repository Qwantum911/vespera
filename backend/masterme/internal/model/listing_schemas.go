package model

import (
	"time"

	"github.com/google/uuid"
)

type CreateListingRequest struct {
	Title       string   `json:"title"`
	Description string   `json:"description"`
	Category    string   `json:"category"`
	City        string   `json:"city"`
	District    string   `json:"district"`
	Photos      []string `json:"photos"`
}

type UpdateListingRequest struct {
	Title       *string   `json:"title"`
	Description *string   `json:"description"`
	Category    *string   `json:"category"`
	City        *string   `json:"city"`
	District    *string   `json:"district"`
	Photos      *[]string `json:"photos"`
}

type ListingResponse struct {
	ID          uuid.UUID `json:"id"`
	UserID      uuid.UUID `json:"user_id"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	Category    string    `json:"category"`
	City        string    `json:"city"`
	District    string    `json:"district"`
	Photos      []string  `json:"photos"`
	IsActive    bool      `json:"is_active"`
	CreatedAt   time.Time `json:"created_at"`
}

type ListingFilter struct {
	City     string
	Category string
	District string
	Limit    int
	Offset   int
}
