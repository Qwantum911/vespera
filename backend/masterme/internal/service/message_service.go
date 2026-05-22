package service

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"

	"github.com/Qwantum911/masterme/internal/model"
	"github.com/Qwantum911/masterme/internal/repository"
)

type MessageStore interface {
	Create(ctx context.Context, listingID, sellerID, buyerID uuid.UUID, message string) error
	GetInbox(ctx context.Context, sellerID uuid.UUID) ([]*model.InboxMessageResponse, error)
	GetSent(ctx context.Context, buyerID uuid.UUID) ([]*model.SentMessageResponse, error)
}

type MessageService struct {
	messages MessageStore
	listings ListingGetter
}

func NewMessageService(messages MessageStore, listings ListingGetter) *MessageService {
	return &MessageService{messages: messages, listings: listings}
}

func (s *MessageService) Send(ctx context.Context, buyerID uuid.UUID, req model.SendMessageRequest) error {
	if req.Message == "" {
		return fmt.Errorf("message cannot be empty")
	}

	listingID, err := uuid.Parse(req.ListingID)
	if err != nil {
		return fmt.Errorf("invalid listing_id: %w", err)
	}

	listing, err := s.listings.GetByID(ctx, listingID)
	if err != nil {
		if errors.Is(err, repository.ErrListingNotFound) {
			return repository.ErrListingNotFound
		}
		return err
	}

	return s.messages.Create(ctx, listingID, listing.UserID, buyerID, req.Message)
}

func (s *MessageService) GetInbox(ctx context.Context, sellerID uuid.UUID) ([]*model.InboxMessageResponse, error) {
	return s.messages.GetInbox(ctx, sellerID)
}

func (s *MessageService) GetSent(ctx context.Context, buyerID uuid.UUID) ([]*model.SentMessageResponse, error) {
	return s.messages.GetSent(ctx, buyerID)
}
