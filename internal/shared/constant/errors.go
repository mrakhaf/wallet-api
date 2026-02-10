package constant

import "errors"

var (
	ErrNotFound  = errors.New("record not found")
	ErrDuplicate = errors.New("duplicate record")
	ErrDatabase  = errors.New("database error")
)

const (
	ErrUserNotFound        = "user not found"
	ErrInvalidUserIDFormat = "Invalid user ID format"
)
