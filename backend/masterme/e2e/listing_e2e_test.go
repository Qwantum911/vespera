//go:build integration

package e2e

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	chimiddleware "github.com/go-chi/chi/v5/middleware"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
	_ "github.com/lib/pq"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/postgres"
	"github.com/testcontainers/testcontainers-go/wait"

	"github.com/Qwantum911/masterme/internal/handler"
	authmiddleware "github.com/Qwantum911/masterme/internal/middleware"
	"github.com/Qwantum911/masterme/internal/model"
	"github.com/Qwantum911/masterme/internal/repository"
	"github.com/Qwantum911/masterme/internal/service"
)

func repoRootFromE2E(t *testing.T) string {
	t.Helper()

	_, fname, _, ok := runtime.Caller(1)
	require.True(t, ok)
	return filepath.Clean(filepath.Join(filepath.Dir(fname), ".."))
}

func readGooseUpSQLFile(t *testing.T, abs string) string {
	t.Helper()

	b, err := os.ReadFile(abs)
	require.NoError(t, err)
	s := string(b)
	if i := strings.Index(s, "-- +goose Down"); i >= 0 {
		s = s[:i]
	}
	return strings.TrimSpace(s)
}

func applyMigrations(t *testing.T, ctx context.Context, db *sqlx.DB) {
	t.Helper()

	root := repoRootFromE2E(t)
	m1 := filepath.Join(root, "migrations", "001_create_users.sql")
	m2 := filepath.Join(root, "migrations", "002_create_listings.sql")

	_, err := db.ExecContext(ctx, readGooseUpSQLFile(t, m1))
	require.NoError(t, err)
	_, err = db.ExecContext(ctx, readGooseUpSQLFile(t, m2))
	require.NoError(t, err)
}

func runDockerDiagnostics(tb testing.TB) {
	tb.Helper()

	run := func(name string, args ...string) {
		out, err := exec.Command(name, args...).CombinedOutput()
		tb.Logf("--- %s %v ---\n%s\nerror: %v", name, args, string(out), err)
	}

	run("docker", "version")
	run("docker", "ps")
	if runtime.GOOS == "windows" {
		run("wsl", "--status")
	}
}

func newListingTestDB(t *testing.T) *sqlx.DB {
	t.Helper()

	testcontainers.SkipIfProviderIsNotHealthy(t)

	ctx, cancel := context.WithTimeout(context.Background(), 4*time.Minute)
	t.Cleanup(cancel)

	container, err := postgres.Run(
		ctx,
		"postgres:16-alpine",
		postgres.WithDatabase("masterme_e2e"),
		postgres.WithUsername("masterme"),
		postgres.WithPassword("masterme"),
		testcontainers.WithWaitStrategy(wait.ForListeningPort("5432/tcp")),
	)
	require.NoError(t, err)
	testcontainers.CleanupContainer(t, container)

	dsn, err := container.ConnectionString(ctx, "sslmode=disable")
	require.NoError(t, err)

	db, err := sqlx.ConnectContext(ctx, "postgres", dsn)
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, db.Close()) })

	applyMigrations(t, ctx, db)
	return db
}

func newListingE2EServer(t *testing.T) (*httptest.Server, *sqlx.DB) {
	t.Helper()

	db := newListingTestDB(t)
	const jwtSecret = "e2e-jwt-secret"

	userRepo := repository.NewUserRepository(db)
	authService := service.NewAuthService(userRepo, jwtSecret)
	authHandler := handler.NewAuthHandler(authService)
	listingRepo := repository.NewListingRepository(db)
	listingService := service.NewListingService(listingRepo)
	listingHandler := handler.NewListingHandler(listingService)

	r := chi.NewRouter()
	r.Use(chimiddleware.RequestID)
	r.Route("/api/v1", func(api chi.Router) {
		authHandler.RegisterRoutes(api)
		api.Group(func(priv chi.Router) {
			priv.Use(authmiddleware.Auth(jwtSecret))
			listingHandler.RegisterRoutes(priv)
		})
	})

	srv := httptest.NewServer(r)
	t.Cleanup(srv.Close)
	return srv, db
}

func uniquePhone() string {
	digits := strings.ReplaceAll(uuid.New().String(), "-", "")[:31]
	return "+" + digits
}

func postJSON(t *testing.T, url string, body string, headers map[string]string) *http.Response {
	t.Helper()

	req, err := http.NewRequest(http.MethodPost, url, bytes.NewBufferString(body))
	require.NoError(t, err)
	req.Header.Set("Content-Type", "application/json")
	for k, v := range headers {
		req.Header.Set(k, v)
	}

	res, err := http.DefaultClient.Do(req)
	require.NoError(t, err)
	return res
}

func doMethod(t *testing.T, method, url, body string, headers map[string]string) *http.Response {
	t.Helper()

	var rdr io.Reader
	if body != "" {
		rdr = bytes.NewBufferString(body)
	}
	req, err := http.NewRequest(method, url, rdr)
	require.NoError(t, err)
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	res, err := http.DefaultClient.Do(req)
	require.NoError(t, err)
	return res
}

func registerUser(t *testing.T, base, phone, password string) {
	t.Helper()

	body := fmt.Sprintf(`{"phone":%q,"password":%q,"role":"client"}`, phone, password)
	res := postJSON(t, base+"/api/v1/auth/register", body, nil)
	t.Cleanup(func() { _ = res.Body.Close() })
	require.Equal(t, http.StatusCreated, res.StatusCode)
}

func loginToken(t *testing.T, base, phone, password string) string {
	t.Helper()

	body := fmt.Sprintf(`{"phone":%q,"password":%q}`, phone, password)
	res := postJSON(t, base+"/api/v1/auth/login", body, nil)
	t.Cleanup(func() { _ = res.Body.Close() })
	require.Equal(t, http.StatusOK, res.StatusCode)

	var ar model.AuthResponse
	require.NoError(t, json.NewDecoder(res.Body).Decode(&ar))
	require.NotEmpty(t, ar.AccessToken)
	return ar.AccessToken
}

func authHeader(token string) map[string]string {
	if token == "" {
		return nil
	}
	return map[string]string{"Authorization": "Bearer " + token}
}

func assertListingJSONContract(t *testing.T, raw []byte) {
	t.Helper()

	var m map[string]json.RawMessage
	require.NoError(t, json.Unmarshal(raw, &m))
	_, hasUpdated := m["updated_at"]
	assert.False(t, hasUpdated, "response must not include updated_at")

	rawPhotos, ok := m["photos"]
	require.True(t, ok)
	var photosArr []interface{}
	require.NoError(t, json.Unmarshal(rawPhotos, &photosArr))
	require.NotNil(t, photosArr)
}

func requireDockerOrDiag(t *testing.T) {
	t.Helper()
	out, err := exec.Command("docker", "version").CombinedOutput()
	if err != nil {
		runDockerDiagnostics(t)
		t.Skipf("Docker not available (%v). Output: %s — start Docker Desktop and integrate WSL if needed.", err, strings.TrimSpace(string(out)))
	}
}

func TestListingE2E_FullLifecycle(t *testing.T) {
	requireDockerOrDiag(t)

	srv, _ := newListingE2EServer(t)
	pass := "secret123456"
	phoneA := uniquePhone()
	registerUser(t, srv.URL, phoneA, pass)
	tok := loginToken(t, srv.URL, phoneA, pass)

	body := `{
		"title":"Lifecycle table",
		"description":"Round",
		"category":"мебель","city":"Tashkent","district":"Center",
		"photos":["http://127.0.0.1/1.jpg","http://127.0.0.1/2.jpg"]
	}`

	cr := postJSON(t, srv.URL+"/api/v1/listings", body, authHeader(tok))
	defer cr.Body.Close()
	require.Equal(t, http.StatusCreated, cr.StatusCode)

	crBytes, _ := io.ReadAll(cr.Body)
	assertListingJSONContract(t, crBytes)

	var listing model.ListingResponse
	require.NoError(t, json.Unmarshal(crBytes, &listing))
	assert.Len(t, listing.Photos, 2)

	g1 := doMethod(t, http.MethodGet, srv.URL+"/api/v1/listings/"+listing.ID.String(), "", authHeader(tok))
	defer g1.Body.Close()
	require.Equal(t, http.StatusOK, g1.StatusCode)

	gBytes, _ := io.ReadAll(g1.Body)
	assertListingJSONContract(t, gBytes)

	gall := doMethod(t, http.MethodGet, srv.URL+"/api/v1/listings", "", authHeader(tok))
	defer gall.Body.Close()
	require.Equal(t, http.StatusOK, gall.StatusCode)

	var all []model.ListingResponse
	require.NoError(t, json.NewDecoder(gall.Body).Decode(&all))
	assert.NotEmpty(t, all)

	t.Run("update", func(t *testing.T) {
		upBody := `{"title":"Обновлено lifecycle"}`
		up := doMethod(t, http.MethodPut, srv.URL+"/api/v1/listings/"+listing.ID.String(), upBody, authHeader(tok))
		defer up.Body.Close()
		require.Equal(t, http.StatusOK, up.StatusCode)
		upRaw, err := io.ReadAll(up.Body)
		require.NoError(t, err)
		assertListingJSONContract(t, upRaw)

		var parsed model.ListingResponse
		require.NoError(t, json.Unmarshal(upRaw, &parsed))
		assert.Equal(t, "Обновлено lifecycle", parsed.Title)
	})

	t.Run("delete", func(t *testing.T) {
		del := doMethod(t, http.MethodDelete, srv.URL+"/api/v1/listings/"+listing.ID.String(), "", authHeader(tok))
		defer del.Body.Close()
		require.Equal(t, http.StatusNoContent, del.StatusCode)

		g := doMethod(t, http.MethodGet, srv.URL+"/api/v1/listings/"+listing.ID.String(), "", authHeader(tok))
		defer g.Body.Close()
		require.Equal(t, http.StatusNotFound, g.StatusCode)
	})
}

func TestListingE2E_OwnerIsolation(t *testing.T) {
	requireDockerOrDiag(t)

	srv, _ := newListingE2EServer(t)
	pass := "secret123456"
	phoneA, phoneB := uniquePhone(), uniquePhone()
	registerUser(t, srv.URL, phoneA, pass)
	registerUser(t, srv.URL, phoneB, pass)
	tokA := loginToken(t, srv.URL, phoneA, pass)
	tokB := loginToken(t, srv.URL, phoneB, pass)

	body := `{"title":"A item","description":"d","category":"техника","city":"c","district":"d","photos":[]}`
	cr := postJSON(t, srv.URL+"/api/v1/listings", body, authHeader(tokA))
	defer cr.Body.Close()
	require.Equal(t, http.StatusCreated, cr.StatusCode)
	var listing model.ListingResponse
	require.NoError(t, json.NewDecoder(cr.Body).Decode(&listing))

	up := doMethod(t, http.MethodPut, srv.URL+"/api/v1/listings/"+listing.ID.String(), `{"title":"hacked"}`, authHeader(tokB))
	defer up.Body.Close()
	require.Equal(t, http.StatusForbidden, up.StatusCode)

	del := doMethod(t, http.MethodDelete, srv.URL+"/api/v1/listings/"+listing.ID.String(), "", authHeader(tokB))
	defer del.Body.Close()
	require.Equal(t, http.StatusForbidden, del.StatusCode)

	read := doMethod(t, http.MethodGet, srv.URL+"/api/v1/listings/"+listing.ID.String(), "", authHeader(tokB))
	defer read.Body.Close()
	require.Equal(t, http.StatusOK, read.StatusCode)
}

func TestListingE2E_AuthErrors(t *testing.T) {
	requireDockerOrDiag(t)

	srv, _ := newListingE2EServer(t)

	res, err := http.Get(srv.URL + "/api/v1/listings")
	require.NoError(t, err)
	defer res.Body.Close()
	require.Equal(t, http.StatusUnauthorized, res.StatusCode)

	bad := doMethod(t, http.MethodGet, srv.URL+"/api/v1/listings", "", map[string]string{"Authorization": "Bearer X"})
	defer bad.Body.Close()
	require.Equal(t, http.StatusUnauthorized, bad.StatusCode)

	token, err := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"sub":  uuid.New().String(),
		"role": model.RoleClient,
		"iat":  time.Now().Add(-2 * time.Hour).Unix(),
		"exp":  time.Now().Add(-1 * time.Hour).Unix(),
	}).SignedString([]byte("e2e-jwt-secret"))
	require.NoError(t, err)

	expired := doMethod(t, http.MethodGet, srv.URL+"/api/v1/listings", "", map[string]string{"Authorization": "Bearer " + token})
	defer expired.Body.Close()
	require.Equal(t, http.StatusUnauthorized, expired.StatusCode)
}

func TestListingE2E_Validation(t *testing.T) {
	requireDockerOrDiag(t)

	srv, _ := newListingE2EServer(t)
	pass := "secret123456"
	phone := uniquePhone()
	registerUser(t, srv.URL, phone, pass)
	tok := loginToken(t, srv.URL, phone, pass)

	badCat := postJSON(t, srv.URL+"/api/v1/listings", `{
		"title":"x","description":"y","category":"unknown",
		"city":"c","district":"d","photos":[]
	}`, authHeader(tok))
	defer badCat.Body.Close()
	require.Equal(t, http.StatusBadRequest, badCat.StatusCode)

	mal := postJSON(t, srv.URL+"/api/v1/listings", `{`, authHeader(tok))
	defer mal.Body.Close()
	require.Equal(t, http.StatusBadRequest, mal.StatusCode)

	empty := postJSON(t, srv.URL+"/api/v1/listings", ``, authHeader(tok))
	defer empty.Body.Close()
	require.Equal(t, http.StatusBadRequest, empty.StatusCode)
}

func TestListingE2E_Photos(t *testing.T) {
	requireDockerOrDiag(t)

	srv, _ := newListingE2EServer(t)
	pass := "secret123456"
	phone := uniquePhone()
	registerUser(t, srv.URL, phone, pass)
	tok := loginToken(t, srv.URL, phone, pass)

	body := `{"title":"p","description":"d","category":"одежда","city":"c","district":"d",
		"photos":["http://a/1","http://a/2","http://a/3"]}`
	cr := postJSON(t, srv.URL+"/api/v1/listings", body, authHeader(tok))
	defer cr.Body.Close()
	require.Equal(t, http.StatusCreated, cr.StatusCode)
	raw, _ := io.ReadAll(cr.Body)
	assertListingJSONContract(t, raw)
	var created model.ListingResponse
	require.NoError(t, json.Unmarshal(raw, &created))
	require.Len(t, created.Photos, 3)

	t.Run("update_photos", func(t *testing.T) {
		upPhotos := `{"photos":["http://a/new1","http://a/new2"]}`
		up := doMethod(t, http.MethodPut, srv.URL+"/api/v1/listings/"+created.ID.String(), upPhotos, authHeader(tok))
		defer up.Body.Close()
		require.Equal(t, http.StatusOK, up.StatusCode)
		upRaw, err := io.ReadAll(up.Body)
		require.NoError(t, err)
		var refreshed model.ListingResponse
		require.NoError(t, json.Unmarshal(upRaw, &refreshed))
		require.Len(t, refreshed.Photos, 2)
		require.Equal(t, "http://a/new1", refreshed.Photos[0])
	})
	emptyArr := `{"title":"e","description":"d","category":"детское","city":"c","district":"d","photos":[]}`
	e2 := postJSON(t, srv.URL+"/api/v1/listings", emptyArr, authHeader(tok))
	defer e2.Body.Close()
	require.Equal(t, http.StatusCreated, e2.StatusCode)
	e2raw, _ := io.ReadAll(e2.Body)
	assertListingJSONContract(t, e2raw)
}

func TestListingE2E_MultipleUsersAndListings(t *testing.T) {
	requireDockerOrDiag(t)

	srv, _ := newListingE2EServer(t)
	pass := "secret123456"
	p1, p2 := uniquePhone(), uniquePhone()
	registerUser(t, srv.URL, p1, pass)
	registerUser(t, srv.URL, p2, pass)
	t1 := loginToken(t, srv.URL, p1, pass)
	t2 := loginToken(t, srv.URL, p2, pass)

	for i, tok := range []string{t1, t2} {
		b := fmt.Sprintf(`{"title":"L%d","description":"d","category":"другое","city":"c","district":"d%d","photos":[]}`, i, i)
		res := postJSON(t, srv.URL+"/api/v1/listings", b, authHeader(tok))
		_ = res.Body.Close()
		require.Equal(t, http.StatusCreated, res.StatusCode)
	}

	gall := doMethod(t, http.MethodGet, srv.URL+"/api/v1/listings", "", authHeader(t1))
	defer gall.Body.Close()
	require.Equal(t, http.StatusOK, gall.StatusCode)
	var out []model.ListingResponse
	require.NoError(t, json.NewDecoder(gall.Body).Decode(&out))
	assert.GreaterOrEqual(t, len(out), 2)
}

func TestListingE2E_Security(t *testing.T) {
	requireDockerOrDiag(t)

	srv, _ := newListingE2EServer(t)
	pass := "secret123456"
	phone := uniquePhone()
	registerUser(t, srv.URL, phone, pass)
	tok := loginToken(t, srv.URL, phone, pass)

	sqlish := `' OR 1=1 --`
	xss := `<script>alert('xss')</script>`
	body := fmt.Sprintf(`{"title":%q,"description":%q,"category":"стройматериалы","city":"c","district":"d","photos":[]}`,
		sqlish, xss)

	res := postJSON(t, srv.URL+"/api/v1/listings", body, authHeader(tok))
	defer res.Body.Close()
	require.Equal(t, http.StatusCreated, res.StatusCode)
	var listing model.ListingResponse
	require.NoError(t, json.NewDecoder(res.Body).Decode(&listing))
	assert.Equal(t, sqlish, listing.Title)
	assert.Equal(t, xss, listing.Description)

	forged, err := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"sub":  uuid.New().String(),
		"role": model.RoleClient,
		"iat":  time.Now().Unix(),
		"exp":  time.Now().Add(time.Hour).Unix(),
	}).SignedString([]byte("wrong-secret"))
	require.NoError(t, err)

	fr := doMethod(t, http.MethodGet, srv.URL+"/api/v1/listings", "", map[string]string{"Authorization": "Bearer " + forged})
	defer fr.Body.Close()
	require.Equal(t, http.StatusUnauthorized, fr.StatusCode)

	huge := strings.Repeat("x", 256*1024)
	oversized := fmt.Sprintf(`{"title":"t","description":%q,"category":"мебель","city":"c","district":"d","photos":[]}`, huge)
	ov := postJSON(t, srv.URL+"/api/v1/listings", oversized, authHeader(tok))
	defer ov.Body.Close()
	assert.Equal(t, http.StatusCreated, ov.StatusCode)

	plain := doMethod(t, http.MethodPost, srv.URL+"/api/v1/listings", "not-json", map[string]string{
		"Authorization": "Bearer " + tok,
		"Content-Type":  "text/plain",
	})
	defer plain.Body.Close()
	require.Equal(t, http.StatusBadRequest, plain.StatusCode)
}

func TestListingE2E_InvalidUUIDPath(t *testing.T) {
	requireDockerOrDiag(t)

	srv, _ := newListingE2EServer(t)
	pass := "secret123456"
	phone := uniquePhone()
	registerUser(t, srv.URL, phone, pass)
	tok := loginToken(t, srv.URL, phone, pass)

	res := doMethod(t, http.MethodGet, srv.URL+"/api/v1/listings/not-a-uuid", "", authHeader(tok))
	defer res.Body.Close()
	require.Equal(t, http.StatusBadRequest, res.StatusCode)
}
