package repository

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"

	"github.com/Qwantum911/masterme/internal/model"
)

type MessageRepository struct {
	db *sqlx.DB
}

func NewMessageRepository(db *sqlx.DB) *MessageRepository {
	return &MessageRepository{db: db}
}

func (r *MessageRepository) Create(ctx context.Context, listingID, sellerID, buyerID uuid.UUID, message string) error {
	_, err := r.db.ExecContext(ctx,
		`INSERT INTO inbox_messages (listing_id, seller_id, buyer_id, message) VALUES ($1, $2, $3, $4)`,
		listingID, sellerID, buyerID, message)
	if err != nil {
		return fmt.Errorf("create message: %w", err)
	}
	return nil
}

func (r *MessageRepository) GetInbox(ctx context.Context, sellerID uuid.UUID) ([]*model.InboxMessageResponse, error) {
	q := `SELECT m.id, m.listing_id, l.title AS listing_title,
	             m.buyer_id, u.phone AS buyer_phone,
	             m.seller_id, m.message, m.sent_at
	      FROM inbox_messages m
	      JOIN listings l ON l.id = m.listing_id
	      JOIN users    u ON u.id = m.buyer_id
	      WHERE m.seller_id = $1
	      ORDER BY m.sent_at DESC`
	rows := make([]*model.InboxMessageResponse, 0)
	if err := r.db.SelectContext(ctx, &rows, q, sellerID); err != nil {
		return nil, fmt.Errorf("get inbox: %w", err)
	}
	return rows, nil
}

func (r *MessageRepository) GetSent(ctx context.Context, buyerID uuid.UUID) ([]*model.SentMessageResponse, error) {
	q := `SELECT m.id, m.listing_id, l.title AS listing_title,
	             m.seller_id, m.message, m.sent_at
	      FROM inbox_messages m
	      JOIN listings l ON l.id = m.listing_id
	      WHERE m.buyer_id = $1
	      ORDER BY m.sent_at DESC`
	rows := make([]*model.SentMessageResponse, 0)
	if err := r.db.SelectContext(ctx, &rows, q, buyerID); err != nil {
		return nil, fmt.Errorf("get sent: %w", err)
	}
	return rows, nil
}
