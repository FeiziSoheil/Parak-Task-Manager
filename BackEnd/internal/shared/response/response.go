package response

import "geo-task-manager/internal/shared/pagination"

// Success is the unified success envelope per API standard (section 20).
type Success[T any] struct {
	Success bool        `json:"success"`
	Data    T           `json:"data"`
	Meta    interface{} `json:"meta,omitempty"`
}

// ErrorBody is the error detail object.
type ErrorBody struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

// Error is the unified error envelope.
type Error struct {
	Success bool      `json:"success"`
	Error   ErrorBody `json:"error"`
}

// OK wraps data without pagination meta.
func OK[T any](data T) Success[T] {
	return Success[T]{Success: true, Data: data}
}

// OKWithMeta wraps data with pagination or other meta.
func OKWithMeta[T any](data T, meta pagination.Meta) Success[T] {
	return Success[T]{Success: true, Data: data, Meta: meta}
}

// Fail builds an error response.
func Fail(code, message string) Error {
	return Error{
		Success: false,
		Error: ErrorBody{
			Code:    code,
			Message: message,
		},
	}
}
