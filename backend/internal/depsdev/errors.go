package depsdev

import "errors"

var (
	// ErrPackageNotFound is returned when deps.dev responds 404 for a package,
	// version, or project lookup.
	ErrPackageNotFound = errors.New("depsdev: package not found")

	// ErrUpstream wraps any other failure (non-2xx, timeout, malformed JSON).
	ErrUpstream = errors.New("depsdev: upstream error")
)
