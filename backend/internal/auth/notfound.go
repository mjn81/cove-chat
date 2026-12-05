package auth

import (
	"errors"

	"cove/backend/internal/db"
)

func isNotFound(err error) bool { return errors.Is(err, db.ErrNotFound) }
