package dependencies

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/gabrieldomanowski/dependency-dashboard/backend/internal/db/testdb"
	"github.com/gabrieldomanowski/dependency-dashboard/backend/internal/depsdev"
)

type stubClient struct {
	score          *float64
	err            error
	calls          int
	lastSystem     string
	lastName       string
	lastVersion    string
}

func (s *stubClient) FetchOpenSSFScore(ctx context.Context, system, name, version string) (*float64, error) {
	s.calls++
	s.lastSystem, s.lastName, s.lastVersion = system, name, version
	return s.score, s.err
}

func ptr[T any](v T) *T { return &v }

func newServiceWithClock(t *testing.T, client DepsDevClient, ttl time.Duration, now func() time.Time) *Service {
	svc := NewService(testdb.New(t), client, "NPM", ttl)
	svc.now = now
	return svc
}

func TestService_Create_Happy(t *testing.T) {
	fixed := time.Date(2026, 4, 24, 10, 0, 0, 0, time.UTC)
	svc := newServiceWithClock(t, &stubClient{score: ptr(6.6)}, time.Hour, func() time.Time { return fixed })

	d, err := svc.Create(context.Background(), "react", ptr("18.2.0"))
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if d.OpenSSFScore == nil || *d.OpenSSFScore != 6.6 {
		t.Errorf("expected score 6.6, got %v", d.OpenSSFScore)
	}
	if !d.LastUpdatedAt.Equal(fixed) {
		t.Errorf("expected last_updated_at=%v, got %v", fixed, d.LastUpdatedAt)
	}
}

func TestService_Create_PassesSystem(t *testing.T) {
	client := &stubClient{score: ptr(6.6)}
	svc := newServiceWithClock(t, client, time.Hour, time.Now)
	if _, err := svc.Create(context.Background(), "react", ptr("18.2.0")); err != nil {
		t.Fatalf("create: %v", err)
	}
	if client.lastSystem != "NPM" || client.lastName != "react" || client.lastVersion != "18.2.0" {
		t.Errorf("client not invoked with expected args: %+v", client)
	}
}

func TestService_Create_PackageNotFound(t *testing.T) {
	svc := newServiceWithClock(t, &stubClient{err: depsdev.ErrPackageNotFound}, time.Hour, time.Now)
	if _, err := svc.Create(context.Background(), "nope", ptr("0.0.1")); !errors.Is(err, depsdev.ErrPackageNotFound) {
		t.Fatalf("expected ErrPackageNotFound, got %v", err)
	}
}

func TestService_Create_Duplicate(t *testing.T) {
	svc := newServiceWithClock(t, &stubClient{score: ptr(6.6)}, time.Hour, time.Now)
	if _, err := svc.Create(context.Background(), "react", ptr("18.2.0")); err != nil {
		t.Fatalf("first: %v", err)
	}
	if _, err := svc.Create(context.Background(), "react", ptr("18.2.0")); !errors.Is(err, ErrConflict) {
		t.Fatalf("expected ErrConflict, got %v", err)
	}
}

func TestService_Get_FreshSkipsRefresh(t *testing.T) {
	now := time.Date(2026, 4, 24, 10, 0, 0, 0, time.UTC)
	client := &stubClient{score: ptr(5.0)}
	svc := newServiceWithClock(t, client, time.Hour, func() time.Time { return now })

	if _, err := svc.Create(context.Background(), "react", ptr("18.2.0")); err != nil {
		t.Fatalf("seed: %v", err)
	}
	before := client.calls
	d, stale, err := svc.Get(context.Background(), "react", ptr("18.2.0"))
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if stale {
		t.Errorf("expected fresh, got stale")
	}
	if client.calls != before {
		t.Errorf("expected no refresh call, got %d extra", client.calls-before)
	}
	if d.OpenSSFScore == nil || *d.OpenSSFScore != 5.0 {
		t.Errorf("unexpected score %v", d.OpenSSFScore)
	}
}

func TestService_Get_StaleTriggersRefresh(t *testing.T) {
	clock := time.Date(2026, 4, 24, 10, 0, 0, 0, time.UTC)
	client := &stubClient{score: ptr(5.0)}
	svc := newServiceWithClock(t, client, time.Hour, func() time.Time { return clock })

	if _, err := svc.Create(context.Background(), "react", ptr("18.2.0")); err != nil {
		t.Fatalf("seed: %v", err)
	}

	// Advance clock past TTL and return a new score.
	clock = clock.Add(2 * time.Hour)
	client.score = ptr(7.7)

	d, stale, err := svc.Get(context.Background(), "react", ptr("18.2.0"))
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if stale {
		t.Errorf("expected fresh after refresh, got stale")
	}
	if d.OpenSSFScore == nil || *d.OpenSSFScore != 7.7 {
		t.Errorf("expected refreshed score 7.7, got %v", d.OpenSSFScore)
	}
}

func TestService_Get_StaleUpstreamFailureReturnsStale(t *testing.T) {
	clock := time.Date(2026, 4, 24, 10, 0, 0, 0, time.UTC)
	client := &stubClient{score: ptr(5.0)}
	svc := newServiceWithClock(t, client, time.Hour, func() time.Time { return clock })

	if _, err := svc.Create(context.Background(), "react", ptr("18.2.0")); err != nil {
		t.Fatalf("seed: %v", err)
	}
	clock = clock.Add(2 * time.Hour)
	client.err = depsdev.ErrUpstream

	d, stale, err := svc.Get(context.Background(), "react", ptr("18.2.0"))
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if !stale {
		t.Errorf("expected stale=true on upstream failure")
	}
	if d.OpenSSFScore == nil || *d.OpenSSFScore != 5.0 {
		t.Errorf("expected cached score 5.0, got %v", d.OpenSSFScore)
	}
}

func TestService_ForceRefresh_PropagatesUpstreamError(t *testing.T) {
	client := &stubClient{score: ptr(5.0)}
	svc := newServiceWithClock(t, client, time.Hour, time.Now)
	if _, err := svc.Create(context.Background(), "react", ptr("18.2.0")); err != nil {
		t.Fatalf("seed: %v", err)
	}
	client.err = depsdev.ErrUpstream
	if _, err := svc.ForceRefresh(context.Background(), "react", ptr("18.2.0")); !errors.Is(err, depsdev.ErrUpstream) {
		t.Fatalf("expected ErrUpstream, got %v", err)
	}
}

func TestService_ForceRefresh_IgnoresTTL(t *testing.T) {
	clock := time.Date(2026, 4, 24, 10, 0, 0, 0, time.UTC)
	client := &stubClient{score: ptr(5.0)}
	svc := newServiceWithClock(t, client, 24*time.Hour, func() time.Time { return clock })
	if _, err := svc.Create(context.Background(), "react", ptr("18.2.0")); err != nil {
		t.Fatalf("seed: %v", err)
	}
	client.score = ptr(9.9) // still within TTL, but force should still refresh
	d, err := svc.ForceRefresh(context.Background(), "react", ptr("18.2.0"))
	if err != nil {
		t.Fatalf("force: %v", err)
	}
	if d.OpenSSFScore == nil || *d.OpenSSFScore != 9.9 {
		t.Errorf("expected 9.9, got %v", d.OpenSSFScore)
	}
}
