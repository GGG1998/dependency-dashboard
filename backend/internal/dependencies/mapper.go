package dependencies

import (
	"database/sql"
	"time"

	"github.com/gabrieldomanowski/dependency-dashboard/backend/internal/dependencies/gen"
)

func fromGetRow(r gen.GetDependencyRow) Dependency {
	return buildDep(r.System, r.Name, r.Version, r.OpenssfScore, r.LastUpdatedAt)
}

func fromListRow(r gen.ListDependenciesRow) Dependency {
	return buildDep(r.System, r.Name, r.Version, r.OpenssfScore, r.LastUpdatedAt)
}

func buildDep(system, name string, version sql.NullString, score sql.NullFloat64, updated time.Time) Dependency {
	d := Dependency{System: system, Name: name, LastUpdatedAt: updated.UTC()}
	if version.Valid {
		v := version.String
		d.Version = &v
	}
	if score.Valid {
		s := score.Float64
		d.OpenSSFScore = &s
	}
	return d
}

func nullString(s *string) sql.NullString {
	if s == nil {
		return sql.NullString{}
	}
	return sql.NullString{String: *s, Valid: true}
}

func nullFloat(f *float64) sql.NullFloat64 {
	if f == nil {
		return sql.NullFloat64{}
	}
	return sql.NullFloat64{Float64: *f, Valid: true}
}

func derefString(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}
