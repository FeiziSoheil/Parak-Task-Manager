package errors

import (
	"errors"
	"net/http"

	domainerr "geo-task-manager/internal/domain"
)

// Code is a machine-readable error identifier for API responses.
type Code string

const (
	CodeValidation       Code = "VALIDATION_ERROR"
	CodeNotFound         Code = "NOT_FOUND"
	CodeUnauthorized     Code = "UNAUTHORIZED"
	CodeForbidden        Code = "FORBIDDEN"
	CodeConflict         Code = "CONFLICT"
	CodeInternal         Code = "INTERNAL_ERROR"
	CodeInvalidInput     Code = "INVALID_INPUT"
	CodeInvalidCredentials Code = "INVALID_CREDENTIALS"
	CodeRateLimit          Code = "RATE_LIMIT_EXCEEDED"
)

// AppError is the application-layer error with HTTP mapping.
type AppError struct {
	Code       Code
	Message    string
	HTTPStatus int
	Err        error
}

func (e *AppError) Error() string {
	if e.Message != "" {
		return e.Message
	}
	if e.Err != nil {
		return e.Err.Error()
	}
	return string(e.Code)
}

func (e *AppError) Unwrap() error {
	return e.Err
}

func New(code Code, message string, httpStatus int) *AppError {
	return &AppError{Code: code, Message: message, HTTPStatus: httpStatus}
}

func FromDomain(err error) *AppError {
	switch {
	case errors.Is(err, domainerr.ErrNotFound):
		return New(CodeNotFound, "resource not found", http.StatusNotFound)
	case errors.Is(err, domainerr.ErrAlreadyExists):
		return New(CodeConflict, "resource already exists", http.StatusConflict)
	case errors.Is(err, domainerr.ErrUnauthorized), errors.Is(err, domainerr.ErrInvalidCredentials):
		return New(CodeUnauthorized, "unauthorized", http.StatusUnauthorized)
	case errors.Is(err, domainerr.ErrForbidden), errors.Is(err, domainerr.ErrNotProjectMember):
		return New(CodeForbidden, "forbidden", http.StatusForbidden)
	case errors.Is(err, domainerr.ErrInvalidInput),
		errors.Is(err, domainerr.ErrInvalidRole),
		errors.Is(err, domainerr.ErrInvalidStatus),
		errors.Is(err, domainerr.ErrInvalidPriority),
		errors.Is(err, domainerr.ErrInvalidLocation):
		return New(CodeInvalidInput, err.Error(), http.StatusBadRequest)
	default:
		return New(CodeInternal, "internal server error", http.StatusInternalServerError)
	}
}
