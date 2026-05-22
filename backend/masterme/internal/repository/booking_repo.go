package repository

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"

	"github.com/Qwantum911/masterme/internal/model"
)

type BookingRepository struct {
	db *sqlx.DB
}

func NewBookingRepository(db *sqlx.DB) *BookingRepository {
	return &BookingRepository{db: db}
}

const bookingSelectSQL = `
	SELECT b.id, b.listing_id, l.title AS listing_title,
	       b.buyer_id, u.phone AS buyer_phone,
	       b.seller_id, b.message, b.status, b.created_at, b.updated_at
	FROM bookings b
	JOIN listings l ON l.id = b.listing_id
	JOIN users    u ON u.id = b.buyer_id`

func (r *BookingRepository) Create(ctx context.Context, listingID, buyerID, sellerID uuid.UUID, message string) (*model.BookingResponse, error) {
	query := `
		INSERT INTO bookings (listing_id, buyer_id, seller_id, message)
		VALUES ($1, $2, $3, $4)
		RETURNING id, created_at, updated_at`

	var id uuid.UUID
	var createdAt, updatedAt interface{}
	row := r.db.QueryRowxContext(ctx, query, listingID, buyerID, sellerID, message)
	if err := row.Scan(&id, &createdAt, &updatedAt); err != nil {
		return nil, fmt.Errorf("create booking: %w", err)
	}
	return r.GetByID(ctx, id)
}

func (r *BookingRepository) GetByID(ctx context.Context, id uuid.UUID) (*model.BookingResponse, error) {
	q := bookingSelectSQL + ` WHERE b.id = $1`
	var b model.BookingResponse
	if err := r.db.GetContext(ctx, &b, q, id); err != nil {
		return nil, fmt.Errorf("get booking by id: %w", err)
	}
	return &b, nil
}

func (r *BookingRepository) GetForSeller(ctx context.Context, sellerID uuid.UUID) ([]*model.BookingResponse, error) {
	q := bookingSelectSQL + ` WHERE b.seller_id = $1 ORDER BY b.created_at DESC`
	rows := make([]*model.BookingResponse, 0)
	if err := r.db.SelectContext(ctx, &rows, q, sellerID); err != nil {
		return nil, fmt.Errorf("get bookings for seller: %w", err)
	}
	return rows, nil
}

func (r *BookingRepository) GetForBuyer(ctx context.Context, buyerID uuid.UUID) ([]*model.BookingResponse, error) {
	q := bookingSelectSQL + ` WHERE b.buyer_id = $1 ORDER BY b.created_at DESC`
	rows := make([]*model.BookingResponse, 0)
	if err := r.db.SelectContext(ctx, &rows, q, buyerID); err != nil {
		return nil, fmt.Errorf("get bookings for buyer: %w", err)
	}
	return rows, nil
}

func (r *BookingRepository) GetBuyerBookingForListing(ctx context.Context, buyerID, listingID uuid.UUID) (*model.BookingResponse, error) {
	q := bookingSelectSQL + ` WHERE b.buyer_id = $1 AND b.listing_id = $2 LIMIT 1`
	var b model.BookingResponse
	if err := r.db.GetContext(ctx, &b, q, buyerID, listingID); err != nil {
		return nil, fmt.Errorf("get buyer booking for listing: %w", err)
	}
	return &b, nil
}

func (r *BookingRepository) UpdateStatus(ctx context.Context, bookingID, sellerID uuid.UUID, status string) error {
	query := `UPDATE bookings SET status = $1, updated_at = NOW() WHERE id = $2 AND seller_id = $3`
	result, err := r.db.ExecContext(ctx, query, status, bookingID, sellerID)
	if err != nil {
		return fmt.Errorf("update booking status: %w", err)
	}
	n, _ := result.RowsAffected()
	if n == 0 {
		return ErrListingNotFound
	}
	return nil
}
