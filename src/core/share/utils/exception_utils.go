package utils

import (
	"fmt"
	"net/http"
)

// AppError represents an application error with status code and message
type AppError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Err     error  `json:"-"`
}

// Error implements the error interface
func (e *AppError) Error() string {
	if e.Err != nil {
		return fmt.Sprintf("%s: %v", e.Message, e.Err)
	}
	return e.Message
}

// Unwrap returns the underlying error
func (e *AppError) Unwrap() error {
	return e.Err
}

// NewAppError creates a new AppError
func NewAppError(code int, message string) *AppError {
	return &AppError{
		Code:    code,
		Message: message,
	}
}

// NewAppErrorWithErr creates a new AppError with underlying error
func NewAppErrorWithErr(code int, message string, err error) *AppError {
	return &AppError{
		Code:    code,
		Message: message,
		Err:     err,
	}
}

// Common error constructors
var (
	// BadRequest creates a 400 Bad Request error
	BadRequest = func(message string) *AppError {
		return NewAppError(http.StatusBadRequest, message)
	}

	// Unauthorized creates a 401 Unauthorized error
	Unauthorized = func(message string) *AppError {
		return NewAppError(http.StatusUnauthorized, message)
	}

	// Forbidden creates a 403 Forbidden error
	Forbidden = func(message string) *AppError {
		return NewAppError(http.StatusForbidden, message)
	}

	// NotFound creates a 404 Not Found error
	NotFound = func(message string) *AppError {
		return NewAppError(http.StatusNotFound, message)
	}

	// Conflict creates a 409 Conflict error
	Conflict = func(message string) *AppError {
		return NewAppError(http.StatusConflict, message)
	}

	// InternalServerError creates a 500 Internal Server Error
	InternalServerError = func(message string) *AppError {
		return NewAppError(http.StatusInternalServerError, message)
	}

	// BadRequestWithErr creates a 400 Bad Request error with underlying error
	BadRequestWithErr = func(message string, err error) *AppError {
		return NewAppErrorWithErr(http.StatusBadRequest, message, err)
	}

	// InternalServerErrorWithErr creates a 500 Internal Server Error with underlying error
	InternalServerErrorWithErr = func(message string, err error) *AppError {
		return NewAppErrorWithErr(http.StatusInternalServerError, message, err)
	}
)

// ErrorResponse represents a standardized error response
type ErrorResponse struct {
	Error   bool   `json:"error"`
	Code    int    `json:"code"`
	Message string `json:"message"`
	Details string `json:"details,omitempty"`
}

// ToErrorResponse converts AppError to ErrorResponse
func (e *AppError) ToErrorResponse() ErrorResponse {
	resp := ErrorResponse{
		Error:   true,
		Code:    e.Code,
		Message: e.Message,
	}
	if e.Err != nil {
		resp.Details = e.Err.Error()
	}
	return resp
}

// IsAppError checks if an error is an AppError
func IsAppError(err error) bool {
	_, ok := err.(*AppError)
	return ok
}

// GetAppError extracts AppError from error, returns nil if not AppError
func GetAppError(err error) *AppError {
	if appErr, ok := err.(*AppError); ok {
		return appErr
	}
	return nil
}

// WrapError wraps an error with a message
func WrapError(err error, message string) error {
	if err == nil {
		return nil
	}
	return fmt.Errorf("%s: %w", message, err)
}

// WrapErrorf wraps an error with a formatted message
func WrapErrorf(err error, format string, args ...interface{}) error {
	if err == nil {
		return nil
	}
	return fmt.Errorf("%s: %w", fmt.Sprintf(format, args...), err)
}

// PanicToError recovers from panic and converts it to error
func PanicToError(fn func()) (err error) {
	defer func() {
		if r := recover(); r != nil {
			if e, ok := r.(error); ok {
				err = e
			} else {
				err = fmt.Errorf("panic: %v", r)
			}
		}
	}()
	fn()
	return nil
}

// PanicToAppError recovers from panic and converts it to AppError
func PanicToAppError(fn func()) (err *AppError) {
	defer func() {
		if r := recover(); r != nil {
			if e, ok := r.(*AppError); ok {
				err = e
			} else if e, ok := r.(error); ok {
				err = InternalServerErrorWithErr("panic occurred", e)
			} else {
				err = InternalServerError(fmt.Sprintf("panic: %v", r))
			}
		}
	}()
	fn()
	return nil
}

// Must panics if error is not nil, otherwise returns value
func Must[T any](value T, err error) T {
	if err != nil {
		panic(err)
	}
	return value
}

// MustAppError panics with AppError if error is not nil
func MustAppError[T any](value T, err error) T {
	if err != nil {
		if appErr := GetAppError(err); appErr != nil {
			panic(appErr)
		}
		panic(InternalServerErrorWithErr("unexpected error", err))
	}
	return value
}

// IgnoreError ignores an error (useful for cleanup operations)
func IgnoreError(err error) {
	// Intentionally empty - just to suppress error
	_ = err
}
