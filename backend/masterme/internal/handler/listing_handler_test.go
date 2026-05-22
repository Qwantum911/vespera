package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	authmiddleware "github.com/Qwantum911/masterme/internal/middleware"
	"github.com/Qwantum911/masterme/internal/model"
	"github.com/Qwantum911/masterme/internal/repository"
	"github.com/Qwantum911/masterme/internal/service"
)

var (
	listingHandlerTestPrincipal   = uuid.MustParse("aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa")
	listingHandlerTestNonOwnerOne = uuid.MustParse("bbbbbbbb-bbbb-bbbb-bbbb-bbbbbbbbbbbb")
)

func attachListingTestUser(parent context.Context, uid uuid.UUID) context.Context {
	return authmiddleware.WithTestUser(parent, uid, model.RoleClient)
}

type listingHandlerFakeStore struct {
	createErr error
	getByIDFn func(ctx context.Context, id uuid.UUID) (*model.Listing, error)
	getAllFn  func(ctx context.Context) ([]*model.Listing, error)

	byID map[uuid.UUID]*model.Listing
}

func newListingHandlerFakeStore() *listingHandlerFakeStore {
	return &listingHandlerFakeStore{byID: make(map[uuid.UUID]*model.Listing)}
}

func (f *listingHandlerFakeStore) Create(_ context.Context, listing *model.Listing) error {
	if f.createErr != nil {
		return f.createErr
	}
	cp := *listing
	f.byID[listing.ID] = &cp
	return nil
}

func (f *listingHandlerFakeStore) GetByID(ctx context.Context, id uuid.UUID) (*model.Listing, error) {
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

func (f *listingHandlerFakeStore) GetAll(ctx context.Context) ([]*model.Listing, error) {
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

func (f *listingHandlerFakeStore) Update(_ context.Context, listing *model.Listing) error {
	if _, ok := f.byID[listing.ID]; !ok {
		return repository.ErrListingNotFound
	}
	cp := *listing
	f.byID[listing.ID] = &cp
	return nil
}

func (f *listingHandlerFakeStore) Delete(_ context.Context, id uuid.UUID) error {
	delete(f.byID, id)
	return nil
}

func listingRouterWithStore(fake *listingHandlerFakeStore) chi.Router {
	svc := service.NewListingService(fake)
	h := NewListingHandler(svc)
	r := chi.NewRouter()
	h.RegisterRoutes(r)
	return r
}

func listingProtectedRouter(fake *listingHandlerFakeStore, jwtSecret string) chi.Router {
	svc := service.NewListingService(fake)
	h := NewListingHandler(svc)
	r := chi.NewRouter()
	r.Group(func(sr chi.Router) {
		sr.Use(authmiddleware.Auth(jwtSecret))
		h.RegisterRoutes(sr)
	})
	return r
}

func executeListingRoute(r chi.Router, method, path string) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(method, path, http.NoBody))
	return rec
}

func assertListingResponseShape(t *testing.T, v model.ListingResponse, allowEmptyCreated bool) {
	t.Helper()

	if !allowEmptyCreated {
		_, err := time.Parse(time.RFC3339Nano, v.CreatedAt.Format(time.RFC3339Nano))
		require.NoError(t, err)
	}
	require.NotNil(t, v.Photos)
	assert.True(t, v.IsActive)
	assert.NotEqual(t, uuid.Nil, v.ID)
	assert.NotEqual(t, uuid.Nil, v.UserID)
}

func assertJSONErrorExact(t *testing.T, rec *httptest.ResponseRecorder, code int, msg string) {
	t.Helper()
	require.Equal(t, code, rec.Code)
	var er model.ErrorResponse
	require.NoError(t, json.NewDecoder(rec.Body).Decode(&er))
	assert.Equal(t, msg, er.Error)
}

func jwtForUser(t *testing.T, secret string, userID uuid.UUID, role string) string {
	t.Helper()
	claims := jwt.MapClaims{
		"sub":  userID.String(),
		"role": role,
		"iat":  time.Now().Unix(),
		"exp":  time.Now().Add(time.Hour).Unix(),
	}
	tok, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte(secret))
	require.NoError(t, err)
	return tok
}

func TestListingHandlerGetAllSuccess(t *testing.T) {
	t.Parallel()

	store := newListingHandlerFakeStore()
	store.byID[uuid.New()] = &model.Listing{
		ID:          uuid.MustParse("aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa"),
		UserID:      uuid.MustParse("bbbbbbbb-bbbb-bbbb-bbbb-bbbbbbbbbbbb"),
		Title:       "T",
		Description: "D",
		Category:    model.CategoryOther,
		City:        "C",
		District:    "Z",
		Photos:      nil,
		IsActive:    true,
		CreatedAt:   time.Date(2026, 1, 10, 12, 0, 0, 0, time.UTC),
		UpdatedAt:   time.Date(2026, 1, 10, 12, 0, 1, 0, time.UTC),
	}
	r := listingRouterWithStore(store)

	req := httptest.NewRequest(http.MethodGet, "/listings", http.NoBody)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)

	require.Equal(t, http.StatusOK, rec.Code)
	require.Equal(t, "application/json", rec.Header().Get("Content-Type"))

	rawBody, readErr := io.ReadAll(rec.Body)
	require.NoError(t, readErr)
	require.NotContains(t, string(rawBody), `"updated_at"`)

	var payloads []model.ListingResponse
	require.NoError(t, json.Unmarshal(rawBody, &payloads))
	require.Len(t, payloads, 1)
	assertListingResponseShape(t, payloads[0], false)
}

func TestListingHandlerGetAllServiceError(t *testing.T) {
	t.Parallel()

	store := newListingHandlerFakeStore()
	store.getAllFn = func(context.Context) ([]*model.Listing, error) {
		return nil, errors.New("db error")
	}

	rec := httptest.NewRecorder()
	listingRouterWithStore(store).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/listings", http.NoBody))

	assertErrorResponse(t, rec, http.StatusInternalServerError, "internal server error")
}

func TestListingHandlerGetByIDSuccess(t *testing.T) {
	t.Parallel()

	id := uuid.MustParse("cccccccc-cccc-cccc-cccc-cccccccccccc")
	store := newListingHandlerFakeStore()
	store.byID[id] = &model.Listing{
		ID:          id,
		UserID:      uuid.MustParse("dddddddd-dddd-dddd-dddd-dddddddddddd"),
		Title:       "Chair",
		Description: "Comfy",
		Category:    model.CategoryFurniture,
		City:        "A",
		District:    "B",
		Photos:      []string{"http://localhost/p.jpg"},
		IsActive:    true,
		CreatedAt:   time.Date(2026, 2, 1, 8, 0, 0, 0, time.UTC),
		UpdatedAt:   time.Date(2026, 2, 1, 9, 0, 0, 0, time.UTC),
	}

	routeCtx := chi.NewRouteContext()
	routeCtx.URLParams.Add("id", id.String())
	req := httptest.NewRequest(http.MethodGet, "/listings/"+id.String(), http.NoBody)
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, routeCtx))

	rec := httptest.NewRecorder()
	listingRouterWithStore(store).ServeHTTP(rec, req)

	require.Equal(t, http.StatusOK, rec.Code)

	var payload model.ListingResponse
	require.NoError(t, json.NewDecoder(rec.Body).Decode(&payload))
	assert.Equal(t, id, payload.ID)
	assertListingResponseShape(t, payload, false)
}

func TestListingHandlerGetByIDInvalidUUID(t *testing.T) {
	t.Parallel()

	rec := executeListingRoute(listingRouterWithStore(newListingHandlerFakeStore()), http.MethodGet, "/listings/not-uuid")
	assertErrorResponse(t, rec, http.StatusBadRequest, "invalid id")
}

func TestListingHandlerGetByIDNotFound(t *testing.T) {
	t.Parallel()

	id := uuid.New()
	routeCtx := chi.NewRouteContext()
	routeCtx.URLParams.Add("id", id.String())
	req := httptest.NewRequest(http.MethodGet, "/listings/"+id.String(), http.NoBody)
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, routeCtx))

	rec := httptest.NewRecorder()
	listingRouterWithStore(newListingHandlerFakeStore()).ServeHTTP(rec, req)

	assertErrorResponse(t, rec, http.StatusNotFound, "listing not found")
}

func TestListingHandlerGetByIDStoreError(t *testing.T) {
	t.Parallel()

	store := newListingHandlerFakeStore()
	store.getByIDFn = func(context.Context, uuid.UUID) (*model.Listing, error) {
		return nil, errors.New("boom")
	}

	id := uuid.New()
	routeCtx := chi.NewRouteContext()
	routeCtx.URLParams.Add("id", id.String())
	req := httptest.NewRequest(http.MethodGet, "/listings/"+id.String(), http.NoBody)
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, routeCtx))

	rec := httptest.NewRecorder()
	listingRouterWithStore(store).ServeHTTP(rec, req)

	assertErrorResponse(t, rec, http.StatusInternalServerError, "internal server error")
}

func TestListingHandlerCreateSuccess(t *testing.T) {
	t.Parallel()

	body := `{
		"title":"Стол","description":"Круглый",
		"category":"мебель","city":"Tashkent","district":"Chilonzor",
		"photos":["http://localhost/a.jpg"]
	}`
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/listings", bytes.NewBufferString(body))
	req = req.WithContext(attachListingTestUser(context.Background(), listingHandlerTestPrincipal))
	req.Header.Set("Content-Type", "application/json")

	listingRouterWithStore(newListingHandlerFakeStore()).ServeHTTP(rec, req)

	require.Equal(t, http.StatusCreated, rec.Code)
	var resp model.ListingResponse
	require.NoError(t, json.NewDecoder(rec.Body).Decode(&resp))
	assertListingResponseShape(t, resp, false)
	require.Equal(t, listingHandlerTestPrincipal, resp.UserID)
}

func TestListingHandlerCreateMissingUserContext(t *testing.T) {
	t.Parallel()

	body := `{"title":"X","description":"Y","category":"мебель","city":"A","district":"B","photos":[]}`
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/listings", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	listingRouterWithStore(newListingHandlerFakeStore()).ServeHTTP(rec, req)

	assertErrorResponse(t, rec, http.StatusUnauthorized, "unauthorized")
}

func TestListingHandlerCreateMalformedJSON(t *testing.T) {
	t.Parallel()

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/listings", bytes.NewBufferString(`{"title"`))
	req = req.WithContext(attachListingTestUser(context.Background(), listingHandlerTestPrincipal))
	req.Header.Set("Content-Type", "application/json")
	listingRouterWithStore(newListingHandlerFakeStore()).ServeHTTP(rec, req)

	assertErrorResponse(t, rec, http.StatusBadRequest, "invalid json body")
}

func TestListingHandlerCreateEmptyBody(t *testing.T) {
	t.Parallel()

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/listings", http.NoBody)
	req = req.WithContext(attachListingTestUser(context.Background(), listingHandlerTestPrincipal))
	req.Header.Set("Content-Type", "application/json")
	listingRouterWithStore(newListingHandlerFakeStore()).ServeHTTP(rec, req)

	assertErrorResponse(t, rec, http.StatusBadRequest, "invalid json body")
}

func TestListingHandlerCreateInvalidCategory(t *testing.T) {
	t.Parallel()

	body := `{
		"title":"X","description":"Y","category":"недопустимая",
		"city":"A","district":"B","photos":[]
	}`
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/listings", bytes.NewBufferString(body))
	req = req.WithContext(attachListingTestUser(context.Background(), listingHandlerTestPrincipal))
	req.Header.Set("Content-Type", "application/json")
	listingRouterWithStore(newListingHandlerFakeStore()).ServeHTTP(rec, req)

	assertJSONErrorExact(t, rec, http.StatusBadRequest, service.ErrInvalidListingCategory.Error())
}

func TestListingHandlerCreateRepoError(t *testing.T) {
	t.Parallel()

	store := newListingHandlerFakeStore()
	store.createErr = errors.New("boom")

	body := `{
		"title":"X","description":"Y","category":"техника",
		"city":"A","district":"B","photos":[]
	}`
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/listings", bytes.NewBufferString(body))
	req = req.WithContext(attachListingTestUser(context.Background(), listingHandlerTestPrincipal))
	req.Header.Set("Content-Type", "application/json")
	listingRouterWithStore(store).ServeHTTP(rec, req)

	assertErrorResponse(t, rec, http.StatusInternalServerError, "internal server error")
}

func TestListingHandlerUpdateNotOwnerForbidden(t *testing.T) {
	t.Parallel()

	id := uuid.MustParse("cccccccc-cccc-cccc-cccc-cccccccccccc")

	store := newListingHandlerFakeStore()
	store.byID[id] = &model.Listing{
		ID:          id,
		UserID:      listingHandlerTestNonOwnerOne,
		Title:       "Old",
		Description: "D",
		Category:    model.CategoryKids,
		City:        "C",
		District:    "Z",
		Photos:      []string{},
		IsActive:    true,
		CreatedAt:   time.Now().UTC().Truncate(time.Hour),
		UpdatedAt:   time.Now().UTC().Truncate(time.Hour),
	}

	routeCtx := chi.NewRouteContext()
	routeCtx.URLParams.Add("id", id.String())
	putCtx := attachListingTestUser(context.Background(), listingHandlerTestPrincipal)
	putCtx = context.WithValue(putCtx, chi.RouteCtxKey, routeCtx)

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPut, "/listings/"+id.String(), strings.NewReader(`{"title":"new"}`))
	req = req.WithContext(putCtx)
	req.Header.Set("Content-Type", "application/json")

	listingRouterWithStore(store).ServeHTTP(rec, req)

	assertJSONErrorExact(t, rec, http.StatusForbidden, service.ErrNotListingOwner.Error())
}

func TestListingHandlerUpdateNotFound(t *testing.T) {
	t.Parallel()

	id := uuid.New()
	routeCtx := chi.NewRouteContext()
	routeCtx.URLParams.Add("id", id.String())
	putCtx := attachListingTestUser(context.Background(), listingHandlerTestPrincipal)
	putCtx = context.WithValue(putCtx, chi.RouteCtxKey, routeCtx)

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPut, "/listings/"+id.String(), strings.NewReader(`{"title":"new"}`))
	req = req.WithContext(putCtx)
	req.Header.Set("Content-Type", "application/json")

	listingRouterWithStore(newListingHandlerFakeStore()).ServeHTTP(rec, req)

	assertErrorResponse(t, rec, http.StatusNotFound, "listing not found")
}

func TestListingHandlerUpdateMalformedJSON(t *testing.T) {
	t.Parallel()

	id := uuid.New()
	routeCtx := chi.NewRouteContext()
	routeCtx.URLParams.Add("id", id.String())
	putCtx := attachListingTestUser(context.Background(), listingHandlerTestPrincipal)
	putCtx = context.WithValue(putCtx, chi.RouteCtxKey, routeCtx)

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPut, "/listings/"+id.String(), strings.NewReader(`broken`))
	req = req.WithContext(putCtx)
	req.Header.Set("Content-Type", "application/json")

	listingRouterWithStore(newListingHandlerFakeStore()).ServeHTTP(rec, req)

	assertErrorResponse(t, rec, http.StatusBadRequest, "invalid json body")
}

func TestListingHandlerDeleteNotOwner(t *testing.T) {
	t.Parallel()

	id := uuid.New()
	store := newListingHandlerFakeStore()
	store.byID[id] = &model.Listing{
		ID: id, UserID: listingHandlerTestNonOwnerOne, Title: "Old", Description: "D",
		Category: model.CategoryClothes, City: "C", District: "Z",
		Photos: []string{}, IsActive: true, CreatedAt: time.Now().UTC(), UpdatedAt: time.Now().UTC(),
	}

	routeCtx := chi.NewRouteContext()
	routeCtx.URLParams.Add("id", id.String())
	delCtx := attachListingTestUser(context.Background(), listingHandlerTestPrincipal)
	delCtx = context.WithValue(delCtx, chi.RouteCtxKey, routeCtx)

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodDelete, "/listings/"+id.String(), http.NoBody)
	req = req.WithContext(delCtx)

	listingRouterWithStore(store).ServeHTTP(rec, req)

	assertJSONErrorExact(t, rec, http.StatusForbidden, service.ErrNotListingOwner.Error())
}

func TestListingHandlerDeleteMissingListing(t *testing.T) {
	t.Parallel()

	id := uuid.New()
	routeCtx := chi.NewRouteContext()
	routeCtx.URLParams.Add("id", id.String())
	delCtx := attachListingTestUser(context.Background(), listingHandlerTestPrincipal)
	delCtx = context.WithValue(delCtx, chi.RouteCtxKey, routeCtx)

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodDelete, "/listings/"+id.String(), http.NoBody)
	req = req.WithContext(delCtx)

	listingRouterWithStore(newListingHandlerFakeStore()).ServeHTTP(rec, req)

	assertErrorResponse(t, rec, http.StatusNotFound, "listing not found")
}

func TestListingHandlerDeleteInvalidID(t *testing.T) {
	t.Parallel()

	r := listingRouterWithStore(newListingHandlerFakeStore())
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodDelete, "/listings/bad", http.NoBody)
	req = req.WithContext(attachListingTestUser(context.Background(), listingHandlerTestPrincipal))
	r.ServeHTTP(rec, req)
	assertErrorResponse(t, rec, http.StatusBadRequest, "invalid id")
}

func TestListingHandlerSecuritySQLAndXSSStoredAsData(t *testing.T) {
	t.Parallel()

	xss := `<script>alert('xss')</script>`
	sqlish := "' OR 1=1 --"
	body := `{
		"title":` + jsonString(xss) + `,
		"description":` + jsonString(sqlish) + `,
		"category":"другое",
		"city":"A","district":"B","photos":[]
	}`

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/listings", bytes.NewBufferString(body))
	req = req.WithContext(attachListingTestUser(context.Background(), listingHandlerTestPrincipal))
	req.Header.Set("Content-Type", "application/json")
	listingRouterWithStore(newListingHandlerFakeStore()).ServeHTTP(rec, req)

	require.Equal(t, http.StatusCreated, rec.Code)
	var resp model.ListingResponse
	require.NoError(t, json.NewDecoder(rec.Body).Decode(&resp))
	assert.Equal(t, xss, resp.Title)
	assert.Equal(t, sqlish, resp.Description)
}

func TestListingHandlerSecurityOversizedBody(t *testing.T) {
	t.Parallel()

	ch := strings.Repeat("a", 512*1024)
	body := `{
		"title":` + jsonString(ch) + `,
		"description":"min",
		"category":"мебель","city":"c","district":"d","photos":[]
	}`

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/listings", bytes.NewBufferString(body))
	req = req.WithContext(attachListingTestUser(context.Background(), listingHandlerTestPrincipal))
	req.Header.Set("Content-Type", "application/json")
	listingRouterWithStore(newListingHandlerFakeStore()).ServeHTTP(rec, req)

	require.Equal(t, http.StatusCreated, rec.Code)
}

func TestListingHandlerWrongContentTypeForwardedToJSONDecoder(t *testing.T) {
	t.Parallel()

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/listings", bytes.NewBufferString("not json"))
	req = req.WithContext(attachListingTestUser(context.Background(), listingHandlerTestPrincipal))
	req.Header.Set("Content-Type", "text/plain")
	listingRouterWithStore(newListingHandlerFakeStore()).ServeHTTP(rec, req)

	assertErrorResponse(t, rec, http.StatusBadRequest, "invalid json body")
}

func jsonString(s string) string {
	b, err := json.Marshal(s)
	if err != nil {
		panic(err)
	}
	return string(b)
}

func TestListingHandlerAuthMissingToken(t *testing.T) {
	t.Parallel()

	const secret = "unit-jwt-secret"
	r := listingProtectedRouter(newListingHandlerFakeStore(), secret)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/listings", http.NoBody))
	require.Equal(t, http.StatusUnauthorized, rec.Code)

	var er model.ErrorResponse
	require.NoError(t, json.NewDecoder(rec.Body).Decode(&er))
	assert.Equal(t, "unauthorized", er.Error)
}

func TestListingHandlerAuthInvalidToken(t *testing.T) {
	t.Parallel()

	const secret = "unit-jwt-secret"
	r := listingProtectedRouter(newListingHandlerFakeStore(), secret)
	req := httptest.NewRequest(http.MethodGet, "/listings", http.NoBody)
	req.Header.Set("Authorization", "Bearer not-a-jwt")
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)

	require.Equal(t, http.StatusUnauthorized, rec.Code)
}

func TestListingHandlerAuthForgedJWT(t *testing.T) {
	t.Parallel()

	const secret = "unit-jwt-secret"
	r := listingProtectedRouter(newListingHandlerFakeStore(), secret)
	token, err := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"sub":  uuid.New().String(),
		"role": model.RoleClient,
		"iat":  time.Now().Unix(),
		"exp":  time.Now().Add(time.Hour).Unix(),
	}).SignedString([]byte("other-secret"))
	require.NoError(t, err)

	req := httptest.NewRequest(http.MethodGet, "/listings", http.NoBody)
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)

	require.Equal(t, http.StatusUnauthorized, rec.Code)
}

func TestListingHandlerAuthValidTokenAllowsGet(t *testing.T) {
	t.Parallel()

	const secret = "unit-jwt-secret"
	store := newListingHandlerFakeStore()

	uid := uuid.New()
	r := listingProtectedRouter(store, secret)
	req := httptest.NewRequest(http.MethodGet, "/listings", http.NoBody)
	req.Header.Set("Authorization", "Bearer "+jwtForUser(t, secret, uid, model.RoleClient))

	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)

	require.Equal(t, http.StatusOK, rec.Code)
}
