package model

import (
	"time"

	"github.com/google/uuid"
)

type BookingResponse struct {
	ID           uuid.UUID `db:"id"            json:"id"`
	ListingID    uuid.UUID `db:"listing_id"    json:"listing_id"`
	ListingTitle string    `db:"listing_title" json:"listing_title"`
	BuyerID      uuid.UUID `db:"buyer_id"      json:"buyer_id"`
	BuyerPhone   string    `db:"buyer_phone"   json:"buyer_phone"`
	SellerID     uuid.UUID `db:"seller_id"     json:"seller_id"`
	Message      string    `db:"message"       json:"message"`
	Status       string    `db:"status"        json:"status"`
	CreatedAt    time.Time `db:"created_at"    json:"created_at"`
	UpdatedAt    time.Time `db:"updated_at"    json:"updated_at"`
}

type CreateBookingRequest struct {
	ListingID string `json:"listing_id"`
	Message   string `json:"message"`
}

type UpdateBookingStatusRequest struct {
	Status string `json:"status"`
}
