package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
	"github.com/lib/pq"

	"github.com/Qwantum911/masterme/internal/model"
)

var (
	ErrListingNotFound = errors.New("listing not found")
)

type ListingRepository struct {
	db *sqlx.DB
}

func NewListingRepository(db *sqlx.DB) *ListingRepository {
	return &ListingRepository{db: db}
}

func (r *ListingRepository) Create(ctx context.Context, listing *model.Listing) error {
	query := `
		INSERT INTO listings (id, user_id, title, description, category, city, district, photos, is_active)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
		RETURNING created_at, updated_at
	`

	err := r.db.QueryRowxContext(
		ctx,
		query,
		listing.ID,
		listing.UserID,
		listing.Title,
		listing.Description,
		listing.Category,
		listing.City,
		listing.District,
		pq.Array(listing.Photos),
		listing.IsActive,
	).Scan(&listing.CreatedAt, &listing.UpdatedAt)
	if err != nil {
		return fmt.Errorf("create listing: %w", err)
	}

	return nil
}

func (r *ListingRepository) GetByID(ctx context.Context, id uuid.UUID) (*model.Listing, error) {
	var listing model.Listing

	query := `
		SELECT id, user_id, title, description, category, city, district, photos, is_active, created_at, updated_at
		FROM listings
		WHERE id = $1
	`

	err := r.db.QueryRowxContext(ctx, query, id).Scan(
		&listing.ID,
		&listing.UserID,
		&listing.Title,
		&listing.Description,
		&listing.Category,
		&listing.City,
		&listing.District,
		pq.Array(&listing.Photos),
		&listing.IsActive,
		&listing.CreatedAt,
		&listing.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrListingNotFound
		}

		return nil, fmt.Errorf("get user by id: %w", err)
	}

	return &listing, nil
}

func (r *ListingRepository) Delete(ctx context.Context, id uuid.UUID) error {
	query := `DELETE FROM listings WHERE id = $1`

	_, err := r.db.ExecContext(ctx, query, id)

	if err != nil {
		return fmt.Errorf("delete listing: %w", err)
	}

	return nil
}

func (r *ListingRepository) Update(ctx context.Context, listing *model.Listing) error {
	query := `
	UPDATE listings
	SET title = $1, description = $2, category = $3,
        city = $4, district = $5, photos = $6, is_active = $7
	WHERE id = $8
	RETURNING updated_at
	`

	err := r.db.QueryRowxContext(
		ctx, query,
		listing.Title,
		listing.Description,
		listing.Category,
		listing.City,
		listing.District,
		pq.Array(listing.Photos),
		listing.IsActive,
		listing.ID,
	).Scan(&listing.UpdatedAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return ErrListingNotFound
		}
		return fmt.Errorf("update listing: %w", err)
	}

	return nil
}

func (r *ListingRepository) GetAll(ctx context.Context, filter model.ListingFilter) ([]*model.Listing, error) {
	query := `
        SELECT id, user_id, title, description, category, city, district, photos, is_active, created_at, updated_at
        FROM listings
        WHERE is_active = true
    `

	args := []any{}
	argIdx := 1

	if filter.City != "" {
		query += fmt.Sprintf(" AND city = $%d", argIdx)
		args = append(args, filter.City)
		argIdx++
	}

	if filter.Category != "" {
		query += fmt.Sprintf(" AND category = $%d", argIdx)
		args = append(args, filter.Category)
		argIdx++
	}

	if filter.District != "" {
		query += fmt.Sprintf(" AND district = $%d", argIdx)
		args = append(args, filter.District)
		argIdx++
	}

	query += " ORDER BY created_at DESC"

	if filter.Limit > 0 {
		query += fmt.Sprintf(" LIMIT $%d", argIdx)
		args = append(args, filter.Limit)
		argIdx++
	} else {
		query += " LIMIT 20" // дефолт
	}

	if filter.Offset > 0 {
		query += fmt.Sprintf(" OFFSET $%d", argIdx)
		args = append(args, filter.Offset)
		argIdx++
	}

	rows, err := r.db.QueryxContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("get all listings: %w", err)
	}
	defer rows.Close()

	var listings []*model.Listing
	for rows.Next() {
		var l model.Listing
		err := rows.Scan(
			&l.ID, &l.UserID, &l.Title, &l.Description,
			&l.Category, &l.City, &l.District,
			pq.Array(&l.Photos),
			&l.IsActive, &l.CreatedAt, &l.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("scan listing: %w", err)
		}
		listings = append(listings, &l)
	}

	if listings == nil {
		listings = []*model.Listing{}
	}

	return listings, nil
}
