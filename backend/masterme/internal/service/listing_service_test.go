package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/Qwantum911/masterme/internal/model"
	"github.com/Qwantum911/masterme/internal/repository"
)

type fakeListingStore struct {
	createErr error
	getByIDFn func(ctx context.Context, id uuid.UUID) (*model.Listing, error)
	getAllFn  func(ctx context.Context) ([]*model.Listing, error)
	updateErr error
	deleteErr error

	created []*model.Listing
	byID    map[uuid.UUID]*model.Listing
	updated []*model.Listing
	deleted []uuid.UUID
}

func newFakeListingStore() *fakeListingStore {
	return &fakeListingStore{
		byID: make(map[uuid.UUID]*model.Listing),
	}
}

func (f *fakeListingStore) Create(_ context.Context, listing *model.Listing) error {
	if f.createErr != nil {
		return f.createErr
	}
	f.created = append(f.created, listing)
	cp := *listing
	f.byID[listing.ID] = &cp
	return nil
}

func (f *fakeListingStore) GetByID(ctx context.Context, id uuid.UUID) (*model.Listing, error) {
	if f.getByIDFn != nil {
		return f.getByIDFn(ctx, id)
	}
	l, ok := f.byID[id]
	if !ok {
		return nil, repository.ErrListingNotFound
	}
	cp := *l
	return &cp, nil
}

func (f *fakeListingStore) GetAll(ctx context.Context) ([]*model.Listing, error) {
	if f.getAllFn != nil {
		return f.getAllFn(ctx)
	}
	out := make([]*model.Listing, 0, len(f.byID))
	for _, l := range f.byID {
		cp := *l
		out = append(out, &cp)
	}
	return out, nil
}

func (f *fakeListingStore) Update(_ context.Context, listing *model.Listing) error {
	if f.updateErr != nil {
		return f.updateErr
	}
	if _, ok := f.byID[listing.ID]; !ok {
		return repository.ErrListingNotFound
	}
	cp := *listing
	f.byID[listing.ID] = &cp
	f.updated = append(f.updated, &cp)
	return nil
}

func (f *fakeListingStore) Delete(_ context.Context, id uuid.UUID) error {
	if f.deleteErr != nil {
		return f.deleteErr
	}
	delete(f.byID, id)
	f.deleted = append(f.deleted, id)
	return nil
}

func validCreateRequest() model.CreateListingRequest {
	return model.CreateListingRequest{
		Title:       "Table",
		Description: "Wooden",
		Category:    model.CategoryFurniture,
		City:        "Tashkent",
		District:    "Centre",
		Photos:      []string{"http://localhost/a.jpg"},
	}
}

func seedListing(store *fakeListingStore, owner uuid.UUID, id uuid.UUID) *model.Listing {
	l := &model.Listing{
		ID:          id,
		UserID:      owner,
		Title:       "Old",
		Description: "Desc",
		Category:    model.CategoryElectronics,
		City:        "A",
		District:    "B",
		Photos:      []string{},
		IsActive:    true,
		CreatedAt:   time.Now().UTC().Truncate(time.Second),
		UpdatedAt:   time.Now().UTC().Truncate(time.Second),
	}
	store.byID[id] = l
	return l
}

func TestListingService_CreateSuccess(t *testing.T) {
	t.Parallel()

	store := newFakeListingStore()
	svc := NewListingService(store)
	owner := uuid.New()
	req := validCreateRequest()

	got, err := svc.Create(context.Background(), owner, req)
	require.NoError(t, err)
	require.NotNil(t, got)
	assert.Equal(t, owner, got.UserID)
	assert.Equal(t, req.Title, got.Title)
	assert.Equal(t, req.Category, got.Category)
	assert.True(t, got.IsActive)
	assert.Len(t, store.created, 1)
	assert.Equal(t, got.ID, store.created[0].ID)
}

func TestListingService_CreateInvalidCategory(t *testing.T) {
	t.Parallel()

	store := newFakeListingStore()
	svc := NewListingService(store)
	req := validCreateRequest()
	req.Category = "invalid"

	got, err := svc.Create(context.Background(), uuid.New(), req)
	require.ErrorIs(t, err, ErrInvalidListingCategory)
	assert.Nil(t, got)
	assert.Empty(t, store.created)
}

func TestListingService_CreateAllValidCategories(t *testing.T) {
	t.Parallel()

	categories := []string{
		model.CategoryFurniture,
		model.CategoryElectronics,
		model.CategoryClothes,
		model.CategoryKids,
		model.CategoryConstruction,
		model.CategoryOther,
	}

	for _, cat := range categories {
		t.Run(cat, func(t *testing.T) {
			store := newFakeListingStore()
			svc := NewListingService(store)
			req := validCreateRequest()
			req.Category = cat

			got, err := svc.Create(context.Background(), uuid.New(), req)
			require.NoError(t, err)
			assert.Equal(t, cat, got.Category)
		})
	}
}

func TestListingService_CreateRepositoryError(t *testing.T) {
	t.Parallel()

	store := newFakeListingStore()
	store.createErr = errors.New("db down")
	svc := NewListingService(store)

	got, err := svc.Create(context.Background(), uuid.New(), validCreateRequest())
	require.Error(t, err)
	assert.Nil(t, got)
}

func TestListingService_GetByIDExists(t *testing.T) {
	t.Parallel()

	store := newFakeListingStore()
	svc := NewListingService(store)
	id := uuid.New()
	owner := uuid.New()
	seedListing(store, owner, id)

	got, err := svc.GetByID(context.Background(), id)
	require.NoError(t, err)
	assert.Equal(t, id, got.ID)
}

func TestListingService_GetByIDNotFound(t *testing.T) {
	t.Parallel()

	store := newFakeListingStore()
	svc := NewListingService(store)

	got, err := svc.GetByID(context.Background(), uuid.New())
	require.ErrorIs(t, err, repository.ErrListingNotFound)
	assert.Nil(t, got)
}

func TestListingService_GetByIDRepositoryError(t *testing.T) {
	t.Parallel()

	store := newFakeListingStore()
	store.getByIDFn = func(context.Context, uuid.UUID) (*model.Listing, error) {
		return nil, errors.New("scan error")
	}
	svc := NewListingService(store)

	got, err := svc.GetByID(context.Background(), uuid.New())
	require.Error(t, err)
	assert.Nil(t, got)
	assert.False(t, errors.Is(err, repository.ErrListingNotFound))
}

func TestListingService_GetAllSlice(t *testing.T) {
	t.Parallel()

	store := newFakeListingStore()
	id := uuid.New()
	seedListing(store, uuid.New(), id)

	svc := NewListingService(store)
	got, err := svc.GetAll(context.Background())
	require.NoError(t, err)
	require.Len(t, got, 1)
	assert.Equal(t, id, got[0].ID)
}

func TestListingService_GetAllEmptySlice(t *testing.T) {
	t.Parallel()

	store := newFakeListingStore()
	store.getAllFn = func(context.Context) ([]*model.Listing, error) {
		return []*model.Listing{}, nil
	}
	svc := NewListingService(store)

	got, err := svc.GetAll(context.Background())
	require.NoError(t, err)
	require.NotNil(t, got)
	assert.Len(t, got, 0)
}

func TestListingService_UpdateSuccessOwner(t *testing.T) {
	t.Parallel()

	store := newFakeListingStore()
	owner := uuid.New()
	id := uuid.New()
	seedListing(store, owner, id)
	newTitle := "Updated"
	desc := "D2"
	req := model.UpdateListingRequest{
		Title:       &newTitle,
		Description: &desc,
	}

	svc := NewListingService(store)
	got, err := svc.Update(context.Background(), owner, id, req)
	require.NoError(t, err)
	assert.Equal(t, newTitle, got.Title)
	assert.Equal(t, desc, got.Description)
}

func TestListingService_UpdateNonOwner(t *testing.T) {
	t.Parallel()

	store := newFakeListingStore()
	owner := uuid.New()
	other := uuid.New()
	id := uuid.New()
	seedListing(store, owner, id)
	newTitle := "X"
	req := model.UpdateListingRequest{Title: &newTitle}

	svc := NewListingService(store)
	got, err := svc.Update(context.Background(), other, id, req)
	require.ErrorIs(t, err, ErrNotListingOwner)
	assert.Nil(t, got)
}

func TestListingService_UpdatePartial(t *testing.T) {
	t.Parallel()

	store := newFakeListingStore()
	owner := uuid.New()
	id := uuid.New()
	seedListing(store, owner, id)

	newDistrict := "North"
	req := model.UpdateListingRequest{District: &newDistrict}

	svc := NewListingService(store)
	got, err := svc.Update(context.Background(), owner, id, req)
	require.NoError(t, err)
	assert.Equal(t, newDistrict, got.District)
	assert.Equal(t, "Old", got.Title)
}

func TestListingService_UpdateInvalidCategory(t *testing.T) {
	t.Parallel()

	store := newFakeListingStore()
	owner := uuid.New()
	id := uuid.New()
	seedListing(store, owner, id)
	bad := "not-a-category"
	req := model.UpdateListingRequest{Category: &bad}

	svc := NewListingService(store)
	got, err := svc.Update(context.Background(), owner, id, req)
	require.ErrorIs(t, err, ErrInvalidListingCategory)
	assert.Nil(t, got)
}

func TestListingService_UpdateListingNotFound(t *testing.T) {
	t.Parallel()

	store := newFakeListingStore()
	svc := NewListingService(store)
	tv := "T"
	req := model.UpdateListingRequest{Title: &tv}

	got, err := svc.Update(context.Background(), uuid.New(), uuid.New(), req)
	require.ErrorIs(t, err, repository.ErrListingNotFound)
	assert.Nil(t, got)
}

func TestListingService_DeleteSuccess(t *testing.T) {
	t.Parallel()

	store := newFakeListingStore()
	owner := uuid.New()
	id := uuid.New()
	seedListing(store, owner, id)

	svc := NewListingService(store)
	err := svc.Delete(context.Background(), owner, id)
	require.NoError(t, err)
	_, err = store.GetByID(context.Background(), id)
	require.ErrorIs(t, err, repository.ErrListingNotFound)
}

func TestListingService_DeleteNonOwner(t *testing.T) {
	t.Parallel()

	store := newFakeListingStore()
	owner := uuid.New()
	other := uuid.New()
	id := uuid.New()
	seedListing(store, owner, id)

	svc := NewListingService(store)
	err := svc.Delete(context.Background(), other, id)
	require.ErrorIs(t, err, ErrNotListingOwner)
}

func TestListingService_DeleteNotFound(t *testing.T) {
	t.Parallel()

	store := newFakeListingStore()
	svc := NewListingService(store)

	err := svc.Delete(context.Background(), uuid.New(), uuid.New())
	require.ErrorIs(t, err, repository.ErrListingNotFound)
}
