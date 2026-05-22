package service

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"

	"github.com/Qwantum911/masterme/internal/model"
	"github.com/Qwantum911/masterme/internal/repository"
)

var (
	ErrBookingNotFound    = errors.New("booking not found")
	ErrBookingForbidden   = errors.New("forbidden")
	ErrInvalidBookingStatus = errors.New("invalid status")
	ErrAlreadyBooked      = errors.New("you already have a booking for this listing")
)

type BookingStore interface {
	Create(ctx context.Context, listingID, buyerID, sellerID uuid.UUID, message string) (*model.BookingResponse, error)
	GetByID(ctx context.Context, id uuid.UUID) (*model.BookingResponse, error)
	GetForSeller(ctx context.Context, sellerID uuid.UUID) ([]*model.BookingResponse, error)
	GetForBuyer(ctx context.Context, buyerID uuid.UUID) ([]*model.BookingResponse, error)
	GetBuyerBookingForListing(ctx context.Context, buyerID, listingID uuid.UUID) (*model.BookingResponse, error)
	UpdateStatus(ctx context.Context, bookingID, sellerID uuid.UUID, status string) error
}

type ListingGetter interface {
	GetByID(ctx context.Context, id uuid.UUID) (*model.Listing, error)
}

type NotifStore interface {
	Create(ctx context.Context, userID uuid.UUID, notifType, title, body string, listingID *uuid.UUID) error
}

type BookingService struct {
	bookings BookingStore
	listings ListingGetter
	notifs   NotifStore
}

func NewBookingService(bookings BookingStore, listings ListingGetter, notifs NotifStore) *BookingService {
	return &BookingService{bookings: bookings, listings: listings, notifs: notifs}
}

func (s *BookingService) Create(ctx context.Context, buyerID uuid.UUID, req model.CreateBookingRequest, buyerPhone string) (*model.BookingResponse, error) {
	listingID, err := uuid.Parse(req.ListingID)
	if err != nil {
		return nil, fmt.Errorf("invalid listing_id: %w", err)
	}

	listing, err := s.listings.GetByID(ctx, listingID)
	if err != nil {
		if errors.Is(err, repository.ErrListingNotFound) {
			return nil, repository.ErrListingNotFound
		}
		return nil, err
	}

	// check not already booked
	existing, _ := s.bookings.GetBuyerBookingForListing(ctx, buyerID, listingID)
	if existing != nil {
		return nil, ErrAlreadyBooked
	}

	b, err := s.bookings.Create(ctx, listingID, buyerID, listing.UserID, req.Message)
	if err != nil {
		return nil, err
	}

	// notify seller
	lid := listingID
	_ = s.notifs.Create(ctx, listing.UserID, "booking_request",
		"Новая заявка на бронь!",
		fmt.Sprintf("%s хочет забронировать «%s»", buyerPhone, listing.Title),
		&lid)

	return b, nil
}

func (s *BookingService) GetForSeller(ctx context.Context, sellerID uuid.UUID) ([]*model.BookingResponse, error) {
	return s.bookings.GetForSeller(ctx, sellerID)
}

func (s *BookingService) GetForBuyer(ctx context.Context, buyerID uuid.UUID) ([]*model.BookingResponse, error) {
	return s.bookings.GetForBuyer(ctx, buyerID)
}

func (s *BookingService) GetBuyerBookingForListing(ctx context.Context, buyerID uuid.UUID, listingIDStr string) (*model.BookingResponse, error) {
	listingID, err := uuid.Parse(listingIDStr)
	if err != nil {
		return nil, fmt.Errorf("invalid listing_id: %w", err)
	}
	b, err := s.bookings.GetBuyerBookingForListing(ctx, buyerID, listingID)
	if err != nil {
		return nil, err
	}
	return b, nil
}

func (s *BookingService) UpdateStatus(ctx context.Context, bookingIDStr string, sellerID uuid.UUID, req model.UpdateBookingStatusRequest) (*model.BookingResponse, error) {
	if req.Status != "approved" && req.Status != "declined" {
		return nil, ErrInvalidBookingStatus
	}

	bookingID, err := uuid.Parse(bookingIDStr)
	if err != nil {
		return nil, fmt.Errorf("invalid booking_id: %w", err)
	}

	b, err := s.bookings.GetByID(ctx, bookingID)
	if err != nil {
		return nil, ErrBookingNotFound
	}
	if b.SellerID != sellerID {
		return nil, ErrBookingForbidden
	}

	if err := s.bookings.UpdateStatus(ctx, bookingID, sellerID, req.Status); err != nil {
		return nil, err
	}

	updated, err := s.bookings.GetByID(ctx, bookingID)
	if err != nil {
		return nil, err
	}

	// notify buyer
	lid := b.ListingID
	if req.Status == "approved" {
		_ = s.notifs.Create(ctx, b.BuyerID, "booking_approved",
			"Бронь подтверждена!",
			fmt.Sprintf("Продавец подтвердил вашу бронь на «%s»", b.ListingTitle),
			&lid)
	} else {
		_ = s.notifs.Create(ctx, b.BuyerID, "booking_declined",
			"Бронь отклонена",
			fmt.Sprintf("К сожалению, продавец отклонил вашу заявку на «%s»", b.ListingTitle),
			&lid)
	}

	return updated, nil
}
