package errors

import (
	"fmt"
	"net/http"
)

type AppError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Type    string `json:"type"`
}

func (e *AppError) Error() string {
	return e.Message
}

func NewAppError(code int, message, errorType string) *AppError {
	return &AppError{
		Code:    code,
		Message: message,
		Type:    errorType,
	}
}

var (
	ErrUserNotFound      = NewAppError(http.StatusNotFound, "User not found", "USER_NOT_FOUND")
	ErrInvalidCredentials = NewAppError(http.StatusUnauthorized, "Invalid username or password", "INVALID_CREDENTIALS")
	ErrUserAlreadyExists = NewAppError(http.StatusConflict, "User already exists", "USER_ALREADY_EXISTS")
	ErrEmailAlreadyExists = NewAppError(http.StatusConflict, "Email already exists", "EMAIL_ALREADY_EXISTS")
	ErrInvalidToken      = NewAppError(http.StatusUnauthorized, "Invalid or expired token", "INVALID_TOKEN")
	ErrTokenExpired      = NewAppError(http.StatusUnauthorized, "Token expired", "TOKEN_EXPIRED")
	ErrInternalServer    = NewAppError(http.StatusInternalServerError, "Internal server error", "INTERNAL_SERVER_ERROR")
	ErrBadRequest        = NewAppError(http.StatusBadRequest, "Bad request", "BAD_REQUEST")
	ErrForbidden         = NewAppError(http.StatusForbidden, "Access forbidden", "FORBIDDEN")
)

func NewValidationError(field, message string) *AppError {
	return NewAppError(
		http.StatusBadRequest,
		fmt.Sprintf("Validation error for field '%s': %s", field, message),
		"VALIDATION_ERROR",
	)
}