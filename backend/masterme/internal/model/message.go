package model

import (
	"time"

	"github.com/google/uuid"
)

type InboxMessageResponse struct {
	ID           uuid.UUID `db:"id"            json:"id"`
	ListingID    uuid.UUID `db:"listing_id"    json:"listing_id"`
	ListingTitle string    `db:"listing_title" json:"listing_title"`
	BuyerID      uuid.UUID `db:"buyer_id"      json:"buyer_id"`
	BuyerPhone   string    `db:"buyer_phone"   json:"buyer_phone"`
	SellerID     uuid.UUID `db:"seller_id"     json:"seller_id"`
	Message      string    `db:"message"       json:"message"`
	SentAt       time.Time `db:"sent_at"       json:"sent_at"`
}

type SentMessageResponse struct {
	ID           uuid.UUID `db:"id"            json:"id"`
	ListingID    uuid.UUID `db:"listing_id"    json:"listing_id"`
	ListingTitle string    `db:"listing_title" json:"listing_title"`
	SellerID     uuid.UUID `db:"seller_id"     json:"seller_id"`
	Message      string    `db:"message"       json:"message"`
	SentAt       time.Time `db:"sent_at"       json:"sent_at"`
}

type SendMessageRequest struct {
	ListingID string `json:"listing_id"`
	Message   string `json:"message"`
}
