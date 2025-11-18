package utils

import "fmt"

// AppError represents a custom application error
type AppError struct {
	Code    int
	Message string
	Details string
}

// Error implements the error interface
func (e *AppError) Error() string {
	if e.Details != "" {
		return fmt.Sprintf("%s (%s)", e.Message, e.Details)
	}
	return e.Message
}

// Common errors
var (
	ErrNotFound           = &AppError{Code: 404, Message: "Resource not found"}
	ErrUnauthorized       = &AppError{Code: 401, Message: "Unauthorized"}
	ErrForbidden          = &AppError{Code: 403, Message: "Forbidden"}
	ErrInvalidRequest     = &AppError{Code: 400, Message: "Invalid request"}
	ErrConflict           = &AppError{Code: 409, Message: "Conflict"}
	ErrInternalServer     = &AppError{Code: 500, Message: "Internal server error"}
	ErrDatabaseError      = &AppError{Code: 500, Message: "Database error"}
)

// NewAppError creates a new app error
func NewAppError(code int, message, details string) *AppError {
	return &AppError{Code: code, Message: message, Details: details}
}