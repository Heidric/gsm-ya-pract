package storage

import "errors"

var (
	ErrFieldNotUnique = errors.New("field not unique")
	ErrEntityNotFound = errors.New("entity not found")
)
