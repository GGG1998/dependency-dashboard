package handlers_test

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gabrieldomanowski/dependency-dashboard/backend/internal/db/testdb"
	"github.com/gabrieldomanowski/dependency-dashboard/backend/internal/dependencies"
	"github.com/gabrieldomanowski/dependency-dashboard/backend/internal/depsdev"
	"github.com/gabrieldomanowski/dependency-dashboard/backend/internal/http/handlers"
	"github.com/go-chi/chi/v5"
)

type stubClient struct {
	score *float64
	err   error
	calls int
}

func (s *stubClient) FetchOpenSSFScore(ctx context.Context, system, name, version string) (*float64, error) {
	s.calls++
	return s.score, s.err
}

func ptr[T any](v T) *T { return &v }

type testEnv struct {
	router *chi.Mux
	svc    *dependencies.Service
	client *stubClient
	db     *sql.DB
}

func newEnv(t *testing.T) *testEnv {
	t.Helper()
	db := testdb.New(t)
	client := &stubClient{score: ptr(5.0)}
	svc := dependencies.NewService(db, client, "NPM", time.Hour)

	r := chi.NewRouter()
	r.Route("/api/v1", func(r chi.Router) {
		handlers.NewDependenciesHandler(svc).Mount(r)
	})
	return &testEnv{router: r, svc: svc, client: client, db: db}
}

func (e *testEnv) do(t *testing.T, method, path string, body any) *httptest.ResponseRecorder {
	t.Helper()
	var reader *bytes.Reader
	if body != nil {
		buf, err := json.Marshal(body)
		if err != nil {
			t.Fatalf("marshal body: %v", err)
		}
		reader = bytes.NewReader(buf)
	} else {
		reader = bytes.NewReader(nil)
	}
	req := httptest.NewRequest(method, path, reader)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	rec := httptest.NewRecorder()
	e.router.ServeHTTP(rec, req)
	return rec
}

func (e *testEnv) doRaw(t *testing.T, method, path, body string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	e.router.ServeHTTP(rec, req)
	return rec
}

func decode[T any](t *testing.T, rec *httptest.ResponseRecorder) T {
	t.Helper()
	var out T
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatalf("decode body %q: %v", rec.Body.String(), err)
	}
	return out
}

func mustSeed(t *testing.T, env *testEnv, name string, version *string, score float64) {
	t.Helper()
	env.client.score = ptr(score)
	env.client.err = nil
	if _, err := env.svc.Create(context.Background(), "NPM", name, version); err != nil {
		t.Fatalf("seed %s: %v", name, err)
	}
}

func backdateAll(t *testing.T, env *testEnv) {
	t.Helper()
	if _, err := env.db.Exec("UPDATE dependencies SET last_updated_at = ?", time.Now().Add(-48*time.Hour)); err != nil {
		t.Fatalf("backdate: %v", err)
	}
}

// ---------- create ----------

func TestCreate_Happy(t *testing.T) {
	env := newEnv(t)
	rec := env.do(t, http.MethodPost, "/api/v1/dependencies", map[string]any{"name": "react", "version": "18.2.0"})
	if rec.Code != http.StatusCreated {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body)
	}
	dep := decode[dependencies.Dependency](t, rec)
	if dep.Name != "react" || dep.Version == nil || *dep.Version != "18.2.0" {
		t.Errorf("unexpected dep %+v", dep)
	}
}

func TestCreate_MissingName(t *testing.T) {
	env := newEnv(t)
	rec := env.do(t, http.MethodPost, "/api/v1/dependencies", map[string]any{"version": "18.2.0"})
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status=%d", rec.Code)
	}
	body := decode[handlers.ErrorBody](t, rec)
	if body.Code != "validation_error" || body.Details["field"] != "name" {
		t.Errorf("unexpected error body %+v", body)
	}
}

func TestCreate_BadJSON(t *testing.T) {
	env := newEnv(t)
	rec := env.doRaw(t, http.MethodPost, "/api/v1/dependencies", "{not json")
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status=%d", rec.Code)
	}
}

func TestCreate_Duplicate(t *testing.T) {
	env := newEnv(t)
	mustSeed(t, env, "react", ptr("18.2.0"), 5.0)
	rec := env.do(t, http.MethodPost, "/api/v1/dependencies", map[string]any{"name": "react", "version": "18.2.0"})
	if rec.Code != http.StatusConflict {
		t.Fatalf("status=%d", rec.Code)
	}
	if decode[handlers.ErrorBody](t, rec).Code != "conflict" {
		t.Errorf("expected conflict code")
	}
}

func TestCreate_PackageNotFound(t *testing.T) {
	env := newEnv(t)
	env.client.err = depsdev.ErrPackageNotFound
	rec := env.do(t, http.MethodPost, "/api/v1/dependencies", map[string]any{"name": "nope"})
	if rec.Code != http.StatusNotFound {
		t.Fatalf("status=%d", rec.Code)
	}
}

func TestCreate_UpstreamError(t *testing.T) {
	env := newEnv(t)
	env.client.err = fmt.Errorf("%w: boom", depsdev.ErrUpstream)
	rec := env.do(t, http.MethodPost, "/api/v1/dependencies", map[string]any{"name": "react"})
	if rec.Code != http.StatusBadGateway {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body)
	}
	if decode[handlers.ErrorBody](t, rec).Code != "upstream_error" {
		t.Errorf("expected upstream_error")
	}
}

// ---------- list ----------

func TestList_Empty(t *testing.T) {
	env := newEnv(t)
	rec := env.do(t, http.MethodGet, "/api/v1/dependencies", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body)
	}
	body := decode[struct {
		Items  []dependencies.Dependency `json:"items"`
		Total  int                       `json:"total"`
		Limit  int                       `json:"limit"`
		Offset int                       `json:"offset"`
	}](t, rec)
	if body.Total != 0 || len(body.Items) != 0 || body.Limit != 50 || body.Offset != 0 {
		t.Errorf("unexpected envelope %+v", body)
	}
}

func TestList_FilterByMinScore(t *testing.T) {
	env := newEnv(t)
	mustSeed(t, env, "low", nil, 2.0)
	mustSeed(t, env, "mid", nil, 5.5)
	mustSeed(t, env, "high", nil, 9.0)

	rec := env.do(t, http.MethodGet, "/api/v1/dependencies?min_openssf_score=5", nil)
	body := decode[struct {
		Items []dependencies.Dependency `json:"items"`
		Total int                       `json:"total"`
	}](t, rec)
	if body.Total != 2 {
		t.Fatalf("expected 2 results, got %d", body.Total)
	}
}

func TestList_FilterByName(t *testing.T) {
	env := newEnv(t)
	mustSeed(t, env, "react", nil, 5.0)
	mustSeed(t, env, "react-dom", nil, 5.0)
	mustSeed(t, env, "vue", nil, 5.0)

	rec := env.do(t, http.MethodGet, "/api/v1/dependencies?name=REACT", nil)
	body := decode[struct {
		Items []dependencies.Dependency `json:"items"`
		Total int                       `json:"total"`
	}](t, rec)
	if body.Total != 2 {
		t.Errorf("expected 2 (case-insensitive), got %d", body.Total)
	}
}

func TestList_BadScore(t *testing.T) {
	env := newEnv(t)
	rec := env.do(t, http.MethodGet, "/api/v1/dependencies?min_openssf_score=42", nil)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status=%d", rec.Code)
	}
	if decode[handlers.ErrorBody](t, rec).Details["field"] != "min_openssf_score" {
		t.Errorf("expected field=min_openssf_score")
	}
}

func TestList_BadLimit(t *testing.T) {
	env := newEnv(t)
	for _, q := range []string{"limit=0", "limit=300", "offset=-1"} {
		rec := env.do(t, http.MethodGet, "/api/v1/dependencies?"+q, nil)
		if rec.Code != http.StatusBadRequest {
			t.Errorf("%s: expected 400, got %d", q, rec.Code)
		}
	}
}

func TestList_Pagination(t *testing.T) {
	env := newEnv(t)
	for i := 0; i < 5; i++ {
		mustSeed(t, env, fmt.Sprintf("p%d", i), nil, float64(i))
	}
	rec := env.do(t, http.MethodGet, "/api/v1/dependencies?limit=2&offset=2", nil)
	body := decode[struct {
		Items  []dependencies.Dependency `json:"items"`
		Total  int                       `json:"total"`
		Limit  int                       `json:"limit"`
		Offset int                       `json:"offset"`
	}](t, rec)
	if body.Total != 5 || len(body.Items) != 2 || body.Limit != 2 || body.Offset != 2 {
		t.Errorf("unexpected %+v", body)
	}
}

// ---------- get ----------

func TestGet_FreshNoStaleHeader(t *testing.T) {
	env := newEnv(t)
	mustSeed(t, env, "react", ptr("18.2.0"), 5.0)
	rec := env.do(t, http.MethodGet, "/api/v1/dependencies/package/react/version/18.2.0", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("status=%d", rec.Code)
	}
	if rec.Header().Get("X-Stale") != "" {
		t.Errorf("did not expect X-Stale header")
	}
}

func TestGet_StaleUpstreamFailureReturnsCachedWithHeader(t *testing.T) {
	env := newEnv(t)
	mustSeed(t, env, "react", ptr("18.2.0"), 5.0)
	backdateAll(t, env)
	env.client.err = depsdev.ErrUpstream

	rec := env.do(t, http.MethodGet, "/api/v1/dependencies/package/react/version/18.2.0", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body)
	}
	if rec.Header().Get("X-Stale") != "true" {
		t.Errorf("expected X-Stale: true")
	}
	dep := decode[dependencies.Dependency](t, rec)
	if dep.OpenSSFScore == nil || *dep.OpenSSFScore != 5.0 {
		t.Errorf("expected cached score 5.0, got %v", dep.OpenSSFScore)
	}
}

func TestGet_StaleRefreshNoHeader(t *testing.T) {
	env := newEnv(t)
	mustSeed(t, env, "react", ptr("18.2.0"), 5.0)
	backdateAll(t, env)
	env.client.score = ptr(8.8)

	rec := env.do(t, http.MethodGet, "/api/v1/dependencies/package/react/version/18.2.0", nil)
	if rec.Header().Get("X-Stale") != "" {
		t.Errorf("did not expect X-Stale header on successful refresh")
	}
	if dep := decode[dependencies.Dependency](t, rec); dep.OpenSSFScore == nil || *dep.OpenSSFScore != 8.8 {
		t.Errorf("expected refreshed 8.8, got %v", dep.OpenSSFScore)
	}
}

func TestGet_NotFound(t *testing.T) {
	env := newEnv(t)
	rec := env.do(t, http.MethodGet, "/api/v1/dependencies/package/missing", nil)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("status=%d", rec.Code)
	}
}

// ---------- delete ----------

func TestDelete_Happy(t *testing.T) {
	env := newEnv(t)
	mustSeed(t, env, "react", ptr("18.2.0"), 5.0)
	rec := env.do(t, http.MethodDelete, "/api/v1/dependencies/package/react/version/18.2.0", nil)
	if rec.Code != http.StatusNoContent {
		t.Fatalf("status=%d", rec.Code)
	}
	if rec.Body.Len() != 0 {
		t.Errorf("expected empty body, got %q", rec.Body)
	}
	if _, _, err := env.svc.Get(context.Background(), "NPM", "react", ptr("18.2.0")); !errors.Is(err, dependencies.ErrNotFound) {
		t.Errorf("expected row gone, got err=%v", err)
	}
}

func TestDelete_NotFound(t *testing.T) {
	env := newEnv(t)
	rec := env.do(t, http.MethodDelete, "/api/v1/dependencies/package/missing", nil)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("status=%d", rec.Code)
	}
}


