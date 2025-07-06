package store

import "errors"

var (
	DatabaseError    = errors.New("internal database error")
	ResourceNotFound = errors.New("resource not found")
)
