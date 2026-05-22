package model

import (
	"time"

	"github.com/google/uuid"
)

type NotificationResponse struct {
	ID        uuid.UUID  `db:"id"         json:"id"`
	Type      string     `db:"type"       json:"type"`
	Title     string     `db:"title"      json:"title"`
	Body      string     `db:"body"       json:"body"`
	ListingID *uuid.UUID `db:"listing_id" json:"listing_id"`
	Read      bool       `db:"read"       json:"read"`
	CreatedAt time.Time  `db:"created_at" json:"created_at"`
}

type UnreadCountResponse struct {
	Count int `json:"count"`
}
