// Package dependencies owns the sync orchestration for tracked dependencies:
// persistence is delegated to sqlc-generated code under ./gen; this file adds
// the deps.dev sync semantics (synchronous on create, lazy TTL refresh on get)
// and maps DB errors to the package sentinels.
package dependencies

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"

	"github.com/gabrieldomanowski/dependency-dashboard/backend/internal/dependencies/gen"
	"github.com/gabrieldomanowski/dependency-dashboard/backend/internal/depsdev"
	"github.com/mattn/go-sqlite3"
)

const (
	defaultListLimit = 50
	maxListLimit     = 200
)

// DepsDevClient is the subset of depsdev.Client the Service consumes; declared
// as an interface so service tests can swap in a stub without real HTTP.
type DepsDevClient interface {
	FetchOpenSSFScore(ctx context.Context, system, name, version string) (*float64, error)
}

// Service implements the sync behavior described in docs/openapi.yaml.
// defaultSystem is applied when callers do not specify an ecosystem.
type Service struct {
	q             *gen.Queries
	client        DepsDevClient
	defaultSystem string
	ttl           time.Duration
	now           func() time.Time
}

// NewService wires a Service around a *sql.DB: sqlc's Queries are built from it.
func NewService(db gen.DBTX, client DepsDevClient, defaultSystem string, ttl time.Duration) *Service {
	return &Service{
		q:             gen.New(db),
		client:        client,
		defaultSystem: defaultSystem,
		ttl:           ttl,
		now:           time.Now,
	}
}

// DefaultSystem exposes the system configured at construction, used by HTTP
// handlers to fall back when the client omits the `type` parameter.
func (s *Service) DefaultSystem() string { return s.defaultSystem }

// Create fetches the score synchronously, persists the record, and returns it.
// Returns depsdev.ErrPackageNotFound when deps.dev cannot resolve the package,
// and ErrConflict when a record for (system, name, version) already exists.
func (s *Service) Create(ctx context.Context, system, name string, version *string) (*Dependency, error) {
	score, err := s.client.FetchOpenSSFScore(ctx, system, name, derefString(version))
	if err != nil {
		return nil, err
	}
	now := s.now().UTC()
	err = s.q.CreateDependency(ctx, gen.CreateDependencyParams{
		System:        system,
		Name:          name,
		Version:       nullString(version),
		OpenssfScore:  nullFloat(score),
		LastUpdatedAt: now,
	})
	if err != nil {
		var sqliteErr sqlite3.Error
		if errors.As(err, &sqliteErr) && sqliteErr.ExtendedCode == sqlite3.ErrConstraintUnique {
			return nil, ErrConflict
		}
		return nil, err
	}
	return &Dependency{
		System:        system,
		Name:          name,
		Version:       version,
		OpenSSFScore:  score,
		LastUpdatedAt: now,
	}, nil
}

// Get reads a record. If its last_updated_at is older than the TTL, attempts a
// refresh; on upstream failure, returns the cached record with stale=true.
func (s *Service) Get(ctx context.Context, system, name string, version *string) (*Dependency, bool, error) {
	d, err := s.getOne(ctx, system, name, version)
	if err != nil {
		return nil, false, err
	}
	return s.maybeRefresh(ctx, d)
}

// Lookup returns the dependency if present, otherwise fetches it from deps.dev
// and persists it. TTL refresh semantics apply on cache hits.
func (s *Service) Lookup(ctx context.Context, system, name string, version *string) (*Dependency, bool, error) {
	d, err := s.getOne(ctx, system, name, version)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			created, cerr := s.Create(ctx, system, name, version)
			if cerr != nil {
				return nil, false, cerr
			}
			return created, false, nil
		}
		return nil, false, err
	}
	return s.maybeRefresh(ctx, d)
}

// Delete removes a record.
func (s *Service) Delete(ctx context.Context, system, name string, version *string) error {
	rows, err := s.q.DeleteDependency(ctx, gen.DeleteDependencyParams{
		System:  system,
		Name:    name,
		Version: nullString(version),
	})
	if err != nil {
		return err
	}
	if rows == 0 {
		return ErrNotFound
	}
	return nil
}

// List returns a filtered, paginated page and the total count of matching rows.
func (s *Service) List(ctx context.Context, f ListFilter) ([]Dependency, int, error) {
	limit := f.Limit
	if limit <= 0 {
		limit = defaultListLimit
	}
	if limit > maxListLimit {
		limit = maxListLimit
	}

	var (
		systemEq any
		nameLike any
		minScore any
	)
	if f.System != nil && *f.System != "" {
		systemEq = *f.System
	}
	if f.Name != nil && *f.Name != "" {
		nameLike = "%" + strings.ToLower(*f.Name) + "%"
	}
	if f.MinOpenSSFScore != nil {
		minScore = *f.MinOpenSSFScore
	}

	rows, err := s.q.ListDependencies(ctx, gen.ListDependenciesParams{
		SystemEq:  systemEq,
		NameLike:  nameLike,
		MinScore:  minScore,
		LimitVal:  int64(limit),
		OffsetVal: int64(f.Offset),
	})
	if err != nil {
		return nil, 0, err
	}

	total, err := s.q.CountDependencies(ctx, gen.CountDependenciesParams{
		SystemEq: systemEq,
		NameLike: nameLike,
		MinScore: minScore,
	})
	if err != nil {
		return nil, 0, err
	}

	out := make([]Dependency, 0, len(rows))
	for _, r := range rows {
		out = append(out, fromListRow(r))
	}
	return out, int(total), nil
}

func (s *Service) getOne(ctx context.Context, system, name string, version *string) (*Dependency, error) {
	row, err := s.q.GetDependency(ctx, gen.GetDependencyParams{
		System:  system,
		Name:    name,
		Version: nullString(version),
	})
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	d := fromGetRow(row)
	return &d, nil
}

func (s *Service) maybeRefresh(ctx context.Context, d *Dependency) (*Dependency, bool, error) {
	if s.now().Sub(d.LastUpdatedAt) < s.ttl {
		return d, false, nil
	}
	refreshed, err := s.refresh(ctx, d)
	if err != nil {
		if errors.Is(err, depsdev.ErrUpstream) {
			return d, true, nil
		}
		return nil, false, err
	}
	return refreshed, false, nil
}

func (s *Service) refresh(ctx context.Context, d *Dependency) (*Dependency, error) {
	score, err := s.client.FetchOpenSSFScore(ctx, d.System, d.Name, derefString(d.Version))
	if err != nil {
		return nil, err
	}
	now := s.now().UTC()
	affected, err := s.q.UpdateDependencyScore(ctx, gen.UpdateDependencyScoreParams{
		OpenssfScore:  nullFloat(score),
		LastUpdatedAt: now,
		System:        d.System,
		Name:          d.Name,
		Version:       nullString(d.Version),
	})
	if err != nil {
		return nil, err
	}
	if affected == 0 {
		return nil, ErrNotFound
	}
	return &Dependency{
		System:        d.System,
		Name:          d.Name,
		Version:       d.Version,
		OpenSSFScore:  score,
		LastUpdatedAt: now,
	}, nil
}
