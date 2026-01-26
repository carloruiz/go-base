package dbutil

import (
	"errors"

	"github.com/jackc/pgx/v5"
)

// ErrNotFound is an alias for pgx.ErrNoRows, providing a friendlier name.
// Callers can use errors.Is(err, dbutil.ErrNotFound) to check for not found errors,
// and it will match pgx.ErrNoRows due to cockroachdb/errors' provenance checking.
var ErrNotFound = pgx.ErrNoRows

// ErrNotAllowed indicates the resource exists but the user doesn't have access.
var ErrNotAllowed = errors.New("not allowed")
