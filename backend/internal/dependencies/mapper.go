package dependencies

import (
	"database/sql"

	"github.com/gabrieldomanowski/dependency-dashboard/backend/internal/dependencies/gen"
)

// fromRow converts a sqlc-generated row into the public Dependency type.
func fromRow(r gen.Dependency) Dependency {
	d := Dependency{Name: r.Name, LastUpdatedAt: r.LastUpdatedAt.UTC()}
	if r.Version.Valid {
		v := r.Version.String
		d.Version = &v
	}
	if r.OpenssfScore.Valid {
		s := r.OpenssfScore.Float64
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
