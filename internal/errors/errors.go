package errors

import "errors"

var (
	ErrDatabaseConnection = errors.New("database connection error")
	ErrDatabaseClose      = errors.New("database connection closing error")
	ErrDatabaseSave       = errors.New("database set error")

	ErrInvalidUrlFormat = errors.New("invalid URL")

	ErrSlugNotFound = errors.New("slug not found")
)
