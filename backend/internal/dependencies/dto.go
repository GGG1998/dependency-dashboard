package dependencies

import "time"

// Dependency is the JSON-friendly view of a record used by the HTTP layer;
// nullable columns surface as Go pointers rather than sql.Null* wrappers.
type Dependency struct {
	System        string    `json:"type"`
	Name          string    `json:"name"`
	Version       *string   `json:"version"`
	OpenSSFScore  *float64  `json:"openssf_score"`
	LastUpdatedAt time.Time `json:"last_updated_at"`
}

// ListFilter mirrors the OpenAPI list query parameters.
type ListFilter struct {
	System          *string
	Name            *string
	MinOpenSSFScore *float64
	Limit           int
	Offset          int
}
