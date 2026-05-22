//go:build integration

package repository

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
	_ "github.com/lib/pq"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/postgres"
	"github.com/testcontainers/testcontainers-go/wait"

	"github.com/Qwantum911/masterme/internal/model"
)

func listingPostgresTestDB(t *testing.T) *sqlx.DB {
	t.Helper()
	testcontainers.SkipIfProviderIsNotHealthy(t)

	ctx, cancel := context.WithTimeout(context.Background(), 12*time.Minute)
	t.Cleanup(cancel)

	container, err := postgres.Run(
		ctx,
		"postgres:16-alpine",
		postgres.WithDatabase("masterme_listing_test"),
		postgres.WithUsername("masterme"),
		postgres.WithPassword("masterme"),
		testcontainers.WithWaitStrategy(
			wait.ForListeningPort("5432/tcp").WithStartupTimeout(5*time.Minute),
		),
	)
	require.NoError(t, err)
	testcontainers.CleanupContainer(t, container)

	dsn, err := container.ConnectionString(ctx, "sslmode=disable")
	require.NoError(t, err)

	db, err := sqlx.ConnectContext(ctx, "postgres", dsn)
	require.NoError(t, err)
	t.Cleanup(func() {
		require.NoError(t, db.Close())
	})

	repoRoot := findRepoRootForTests(t)
	applyListingMigrationsSerially(t, ctx, db,
		filepath.Join(repoRoot, "migrations", "001_create_users.sql"),
		filepath.Join(repoRoot, "migrations", "002_create_listings.sql"),
	)

	return db
}

func findRepoRootForTests(t *testing.T) string {
	t.Helper()

	wd, err := os.Getwd()
	require.NoError(t, err)

	for dir := wd; ; dir = filepath.Dir(dir) {
		fi, err := os.Stat(filepath.Join(dir, "go.mod"))
		if err == nil && !fi.IsDir() {
			return dir
		}
		if filepath.Base(dir) == dir {
			break
		}
	}

	t.Fatal("could not locate module root (go.mod); run tests from repo or internal/repository")
	return ""
}

func applyListingMigrationsSerially(t *testing.T, ctx context.Context, db *sqlx.DB, paths ...string) {
	t.Helper()

	for _, p := range paths {
		sqlText := readGooseUpSQL(t, p)
		_, err := db.ExecContext(ctx, sqlText)
		require.NoError(t, err, "failed applying migration file %s", p)
	}
}

func readGooseUpSQL(t *testing.T, absPath string) string {
	t.Helper()

	b, err := os.ReadFile(absPath)
	require.NoError(t, err)

	s := string(b)
	if idx := strings.Index(s, "-- +goose Down"); idx >= 0 {
		s = s[:idx]
	}
	return strings.TrimSpace(s)
}
func newUniquePhone(t *testing.T) string {
	t.Helper()
	return fmt.Sprintf("+998902%09d", time.Now().UnixNano()%1_000_000_000)
}

func insertUser(t *testing.T, ctx context.Context, db *sqlx.DB) *model.User {
	t.Helper()

	repo := NewUserRepository(db)
	u := &model.User{
		ID:           uuid.New(),
		Phone:        newUniquePhone(t),
		PasswordHash: "$2a$10$integration-test-hash",
		Role:         model.RoleClient,
	}
	require.NoError(t, repo.CreateUser(ctx, u))
	t.Cleanup(func() {
		_, _ = db.ExecContext(context.Background(), `DELETE FROM listings WHERE user_id = $1`, u.ID)
		_, _ = db.ExecContext(context.Background(), `DELETE FROM users WHERE id = $1`, u.ID)
	})
	return u
}

func purgeListings(t *testing.T, ctx context.Context, db *sqlx.DB) {
	t.Helper()

	_, err := db.ExecContext(ctx, `DELETE FROM listings`)
	require.NoError(t, err)
}

func TestListingRepoIntegration_Create(t *testing.T) {
	db := listingPostgresTestDB(t)
	ctx := context.Background()
	owner := insertUser(t, ctx, db)
	repo := NewListingRepository(db)

	l := &model.Listing{
		ID:          uuid.New(),
		UserID:      owner.ID,
		Title:       "Chair",
		Description: "Comfortable",
		Category:    model.CategoryFurniture,
		City:        "Samarkand",
		District:    "Center",
		Photos:      []string{"http://localhost/1.jpg"},
		IsActive:    true,
	}

	require.NoError(t, repo.Create(ctx, l))
	assert.False(t, l.CreatedAt.IsZero())
	assert.False(t, l.UpdatedAt.IsZero())

	got, err := repo.GetByID(ctx, l.ID)
	require.NoError(t, err)
	assert.Equal(t, l.Title, got.Title)
	assert.NotNil(t, got.Photos)
}

func TestListingRepoIntegration_Create_EmptyPhotosStoresAsPGArrayEmpty(t *testing.T) {
	db := listingPostgresTestDB(t)
	ctx := context.Background()
	owner := insertUser(t, ctx, db)
	repo := NewListingRepository(db)

	l := &model.Listing{
		ID: uuid.New(), UserID: owner.ID,
		Title: "No photos", Description: "D",
		Category: model.CategoryOther, City: "A", District: "B",
		Photos:   []string{},
		IsActive: true,
	}
	require.NoError(t, repo.Create(ctx, l))

	got, err := repo.GetByID(ctx, l.ID)
	require.NoError(t, err)
	require.NotNil(t, got.Photos)
	assert.Len(t, got.Photos, 0)
}

func TestListingRepoIntegration_Create_FKViolation(t *testing.T) {
	db := listingPostgresTestDB(t)
	ctx := context.Background()

	repo := NewListingRepository(db)
	l := &model.Listing{
		ID: uuid.New(), UserID: uuid.New(),
		Title: "X", Description: "Y",
		Category: model.CategoryElectronics,
		City:     "c", District: "d", Photos: []string{}, IsActive: true,
	}

	err := repo.Create(ctx, l)
	require.Error(t, err)
	assert.Contains(t, strings.ToLower(err.Error()), "foreign key")
}

func TestListingRepoIntegration_Create_CheckConstraintInvalidCategory(t *testing.T) {
	db := listingPostgresTestDB(t)
	ctx := context.Background()

	owner := insertUser(t, ctx, db)

	_, err := db.ExecContext(ctx, `
INSERT INTO listings (id, user_id, title, description, category, city, district, photos, is_active)
VALUES ($1, $2, 't', 'd', $3, 'c', 'z', '{}', true)`,
		uuid.New(), owner.ID, "invalid_cat")
	require.Error(t, err)
}

func TestListingRepoIntegration_GetByID_Existing(t *testing.T) {
	db := listingPostgresTestDB(t)
	ctx := context.Background()
	owner := insertUser(t, ctx, db)
	repo := NewListingRepository(db)

	id := uuid.New()
	l := &model.Listing{
		ID: id, UserID: owner.ID,
		Title: "found", Description: "D",
		Category: model.CategoryClothes, City: "c", District: "d",
		Photos: []string{}, IsActive: true,
	}
	require.NoError(t, repo.Create(ctx, l))

	got, err := repo.GetByID(ctx, id)
	require.NoError(t, err)
	require.Equal(t, id, got.ID)
}

func TestListingRepoIntegration_GetByID_NotFound(t *testing.T) {
	db := listingPostgresTestDB(t)
	ctx := context.Background()

	_, err := NewListingRepository(db).GetByID(ctx, uuid.New())
	require.ErrorIs(t, err, ErrListingNotFound)
}

func TestListingRepoIntegration_GetAll_ActiveOnly_SortedDESC(t *testing.T) {
	db := listingPostgresTestDB(t)
	ctx := context.Background()

	owner := insertUser(t, ctx, db)
	repo := NewListingRepository(db)
	purgeListings(t, ctx, db)

	first := &model.Listing{
		ID: uuid.New(), UserID: owner.ID,
		Title: "Older", Description: "D",
		Category: model.CategoryKids, City: "c", District: "d",
		Photos: []string{}, IsActive: true,
	}
	require.NoError(t, repo.Create(ctx, first))
	time.Sleep(50 * time.Millisecond)

	second := &model.Listing{
		ID: uuid.New(), UserID: owner.ID,
		Title: "Newer", Description: "D",
		Category: model.CategoryConstruction, City: "c", District: "d",
		Photos: []string{}, IsActive: true,
	}
	require.NoError(t, repo.Create(ctx, second))

	got, err := repo.GetAll(ctx)
	require.NoError(t, err)
	require.GreaterOrEqual(t, len(got), 2)
	idxOld, idxNew := -1, -1
	for i, x := range got {
		if x.ID == first.ID {
			idxOld = i
		}
		if x.ID == second.ID {
			idxNew = i
		}
	}
	require.NotEqual(t, -1, idxOld)
	require.NotEqual(t, -1, idxNew)
	assert.True(t, idxNew < idxOld)

	_, err = db.ExecContext(ctx,
		`UPDATE listings SET is_active = FALSE WHERE id = $1`, second.ID)
	require.NoError(t, err)

	afterInactive, err := repo.GetAll(ctx)
	require.NoError(t, err)
	for _, row := range afterInactive {
		assert.NotEqual(t, second.ID, row.ID)
	}
}

func TestListingRepoIntegration_GetAll_Empty(t *testing.T) {
	db := listingPostgresTestDB(t)
	ctx := context.Background()

	purgeListings(t, ctx, db)

	got, err := NewListingRepository(db).GetAll(ctx)
	require.NoError(t, err)
	require.NotNil(t, got)
	assert.Len(t, got, 0)
}

func TestListingRepoIntegration_Update_AllFields_UpdatedAtTrigger(t *testing.T) {
	db := listingPostgresTestDB(t)
	ctx := context.Background()

	owner := insertUser(t, ctx, db)
	repo := NewListingRepository(db)

	l := &model.Listing{
		ID: uuid.New(), UserID: owner.ID,
		Title: "OldTitle", Description: "OldDesc",
		Category: model.CategoryElectronics, City: "A", District: "B",
		Photos: []string{"http://localhost/a"}, IsActive: true,
	}
	require.NoError(t, repo.Create(ctx, l))

	beforeUpdate := l.UpdatedAt
	time.Sleep(50 * time.Millisecond)

	l.Title = "NewTitle"
	l.Description = "NewDesc"
	l.Category = model.CategoryOther
	l.City = "C2"
	l.District = "D2"
	l.Photos = []string{"http://localhost/b"}
	l.IsActive = true

	require.NoError(t, repo.Update(ctx, l))
	assert.True(t, l.UpdatedAt.After(beforeUpdate) || !l.UpdatedAt.Equal(beforeUpdate))

	got, err := repo.GetByID(ctx, l.ID)
	require.NoError(t, err)
	assert.Equal(t, "NewTitle", got.Title)
	assert.Equal(t, model.CategoryOther, got.Category)
}

func TestListingRepoIntegration_Update_NotFound(t *testing.T) {
	db := listingPostgresTestDB(t)
	ctx := context.Background()

	owner := insertUser(t, ctx, db)
	repo := NewListingRepository(db)

	err := repo.Update(ctx, &model.Listing{
		ID: uuid.New(), UserID: owner.ID,
		Title: "X", Description: "Y",
		Category: model.CategoryFurniture, City: "c", District: "d",
		Photos: []string{}, IsActive: true,
	})
	require.ErrorIs(t, err, ErrListingNotFound)
}

func TestListingRepoIntegration_Delete_Success_ThenNotFound(t *testing.T) {
	db := listingPostgresTestDB(t)
	ctx := context.Background()

	owner := insertUser(t, ctx, db)
	repo := NewListingRepository(db)

	l := &model.Listing{
		ID: uuid.New(), UserID: owner.ID,
		Title: "X", Description: "Y",
		Category: model.CategoryClothes, City: "c", District: "d",
		Photos: []string{}, IsActive: true,
	}
	require.NoError(t, repo.Create(ctx, l))

	require.NoError(t, repo.Delete(ctx, l.ID))
	_, err := repo.GetByID(ctx, l.ID)
	require.ErrorIs(t, err, ErrListingNotFound)
}

func TestListingRepoIntegration_Delete_OnUserCascade(t *testing.T) {
	db := listingPostgresTestDB(t)
	ctx := context.Background()

	owner := insertUser(t, ctx, db)
	repo := NewListingRepository(db)

	l := &model.Listing{
		ID: uuid.New(), UserID: owner.ID,
		Title: "X", Description: "Y",
		Category: model.CategoryElectronics, City: "c", District: "d",
		Photos: []string{}, IsActive: true,
	}
	require.NoError(t, repo.Create(ctx, l))

	_, err := db.ExecContext(ctx, `DELETE FROM users WHERE id = $1`, owner.ID)
	require.NoError(t, err)

	var count int
	require.NoError(t, db.GetContext(ctx, &count, `SELECT COUNT(*) FROM listings WHERE id = $1`, l.ID))
	assert.Equal(t, 0, count)
}
