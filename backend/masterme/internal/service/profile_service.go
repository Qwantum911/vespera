package service

import (
	"context"
	"errors"
	"strings"

	"github.com/google/uuid"

	"github.com/Qwantum911/masterme/internal/model"
	"github.com/Qwantum911/masterme/internal/repository"
)

// maxAvatarLen is 200 KB of base64. Compressed avatars (400×400 JPEG 85%) are
// typically ~40 KB. Anything larger was uploaded before compression was added.
const maxAvatarLen = 200 * 1024

// sanitizeAvatar strips oversized data URLs from profile responses so that old
// uncompressed avatars stored in the DB don't cause multi-MB API responses.
func sanitizeAvatar(s string) string {
	if strings.HasPrefix(s, "data:") && len(s) > maxAvatarLen {
		return ""
	}
	return s
}

var ErrProfileNameTooLong = errors.New("name must be at most 100 characters")

type ProfileStore interface {
	GetUserByID(ctx context.Context, userID uuid.UUID) (*model.User, error)
	UpdateProfile(ctx context.Context, userID uuid.UUID, name string, avatar string) error
}

type ProfileService struct {
	users ProfileStore
}

func NewProfileService(users ProfileStore) *ProfileService {
	return &ProfileService{users: users}
}

func (s *ProfileService) GetProfile(ctx context.Context, userID uuid.UUID) (*model.ProfileResponse, error) {
	user, err := s.users.GetUserByID(ctx, userID)
	if err != nil {
		if errors.Is(err, repository.ErrUserNotFound) {
			return nil, repository.ErrUserNotFound
		}
		return nil, err
	}

	return profileResponseFromUser(user), nil
}

func (s *ProfileService) UpdateProfile(ctx context.Context, userID uuid.UUID, req model.UpdateProfileRequest) (*model.ProfileResponse, error) {
	name := strings.TrimSpace(req.Name)
	avatar := sanitizeAvatar(strings.TrimSpace(req.Avatar))

	if len([]rune(name)) > 100 {
		return nil, ErrProfileNameTooLong
	}

	if err := s.users.UpdateProfile(ctx, userID, name, avatar); err != nil {
		if errors.Is(err, repository.ErrUserNotFound) {
			return nil, repository.ErrUserNotFound
		}
		return nil, err
	}

	return s.GetProfile(ctx, userID)
}

func profileResponseFromUser(user *model.User) *model.ProfileResponse {
	return &model.ProfileResponse{
		ID:        user.ID,
		Phone:     user.Phone,
		Role:      user.Role,
		Name:      user.Name,
		Avatar:    sanitizeAvatar(user.Avatar),
		CreatedAt: user.CreatedAt,
		UpdatedAt: user.UpdatedAt,
	}
}
