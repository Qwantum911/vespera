package service

import (
	"context"
	"errors"

	"github.com/google/uuid"

	"github.com/Qwantum911/masterme/internal/model"
	"github.com/Qwantum911/masterme/internal/repository"
)

var (
	ErrInvalidListingCategory = errors.New("invalid category")
	ErrNotListingOwner        = errors.New("you are not the owner of this listing")
)

type ListingStore interface {
    Create(ctx context.Context, listing *model.Listing) error
    GetByID(ctx context.Context, id uuid.UUID) (*model.Listing, error)
    GetAll(ctx context.Context, filter model.ListingFilter) ([]*model.Listing, error)
    Update(ctx context.Context, listing *model.Listing) error
    Delete(ctx context.Context, id uuid.UUID) error
}

type ListingService struct {
	listings ListingStore
}

func NewListingService(listings ListingStore) *ListingService {
	return &ListingService{listings: listings}
}

func (s *ListingService) Create(ctx context.Context, userID uuid.UUID, req model.CreateListingRequest) (*model.Listing, error) {
	if !model.IsValidCategory(req.Category) {
		return nil, ErrInvalidListingCategory
	}

	listing := &model.Listing{
		ID:          uuid.New(),
		UserID:      userID,
		Title:       req.Title,
		Description: req.Description,
		Category:    req.Category,
		City:        req.City,
		District:    req.District,
		Photos:      req.Photos,
		IsActive:    true,
	}

	if err := s.listings.Create(ctx, listing); err != nil {
		return nil, err
	}

	return listing, nil
}

func (s *ListingService) GetByID(ctx context.Context, id uuid.UUID) (*model.Listing, error) {
	listing, err := s.listings.GetByID(ctx, id)
	if err != nil {
		if errors.Is(err, repository.ErrListingNotFound) {
			return nil, repository.ErrListingNotFound
		}
		return nil, err
	}

	return listing, nil
}

func (s *ListingService) GetAll(ctx context.Context, filter model.ListingFilter) ([]*model.Listing, error) {
    return s.listings.GetAll(ctx, filter)
}

func (s *ListingService) Update(ctx context.Context, userID uuid.UUID, id uuid.UUID, req model.UpdateListingRequest) (*model.Listing, error) {
	listing, err := s.listings.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	if listing.UserID != userID {
		return nil, ErrNotListingOwner
	}

	if req.Title != nil {
		listing.Title = *req.Title
	}
	if req.Description != nil {
		listing.Description = *req.Description
	}
	if req.Category != nil {
		if !model.IsValidCategory(*req.Category) {
			return nil, ErrInvalidListingCategory
		}
		listing.Category = *req.Category
	}
	if req.City != nil {
		listing.City = *req.City
	}
	if req.District != nil {
		listing.District = *req.District
	}
	if req.Photos != nil {
		listing.Photos = *req.Photos
	}

	if err := s.listings.Update(ctx, listing); err != nil {
		return nil, err
	}

	return listing, nil
}

func (s *ListingService) Delete(ctx context.Context, userID uuid.UUID, id uuid.UUID) error {
	listing, err := s.listings.GetByID(ctx, id)
	if err != nil {
		return err
	}

	if listing.UserID != userID {
		return ErrNotListingOwner
	}

	return s.listings.Delete(ctx, id)
}
