package storage

import "errors"

// ErrNotFound is returned when a lookup matches no rows.
var ErrNotFound = errors.New("storage: not found")

// ErrDuplicate is returned when a unique constraint is violated (e.g. adding
// the same keyword twice).
var ErrDuplicate = errors.New("storage: duplicate")
