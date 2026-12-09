package fixture

import "errors"

var (
	ErrMissing = errors.New("missing")
	ErrTaken   = errors.New("taken")
)
