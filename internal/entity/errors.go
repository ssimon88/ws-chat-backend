// Package entity
package entity

import "errors"

var (
	ErrInternalServer = errors.New("internal server error")
	ErrNotFound       = errors.New("not found")
	ErrConflict       = errors.New("conflict: ")
)
