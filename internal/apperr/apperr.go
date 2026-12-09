package apperr

import (
	"errors"
)

var ErrIDConflict = errors.New("id is already used for another URL")
