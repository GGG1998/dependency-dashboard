package dependencies

import "errors"

var (
	// ErrNotFound is returned when a record does not exist.
	ErrNotFound = errors.New("dependencies: not found")

	// ErrConflict is returned when a unique-key collision occurs on insert.
	ErrConflict = errors.New("dependencies: already exists")
)
