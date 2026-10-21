package httpserver

import (
	"errors"
	"net/http"
)

// AppError is a domain error carrying an HTTP status code.
type AppError struct {
	Status  int
	Code    string
	Message string
}

func (e *AppError) Error() string { return e.Message }

// NewError builds an AppError.
func NewError(status int, code, message string) *AppError {
	return &AppError{Status: status, Code: code, Message: message}
}

// Common constructors.

func BadRequest(msg string) *AppError { return NewError(http.StatusBadRequest, "BAD_REQUEST", msg) }
func Unauthorized(msg string) *AppError {
	return NewError(http.StatusUnauthorized, "UNAUTHORIZED", msg)
}
func Forbidden(msg string) *AppError { return NewError(http.StatusForbidden, "FORBIDDEN", msg) }
func NotFound(msg string) *AppError  { return NewError(http.StatusNotFound, "NOT_FOUND", msg) }
func Conflict(msg string) *AppError  { return NewError(http.StatusConflict, "CONFLICT", msg) }
func TooManyRequests(msg string) *AppError {
	return NewError(http.StatusTooManyRequests, "TOO_MANY_REQUESTS", msg)
}
func Internal(msg string) *AppError { return NewError(http.StatusInternalServerError, "INTERNAL", msg) }

// StatusOf extracts the HTTP status from an error, defaulting to 500.
func StatusOf(err error) int {
	var ae *AppError
	if errors.As(err, &ae) {
		return ae.Status
	}
	return http.StatusInternalServerError
}

// messageOf returns a safe user-facing message.
func messageOf(err error) string {
	var ae *AppError
	if errors.As(err, &ae) {
		if ae.Message != "" {
			return ae.Message
		}
		return ae.Code
	}
	return http.StatusText(http.StatusInternalServerError)
}
