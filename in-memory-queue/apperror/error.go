package apperror

import (
	"errors"
	"fmt"
	"net/http"
)

type AppError struct {
	Message     string
	Code        int
	IsRetryable bool
}

func (e *AppError) Error() string {
	return fmt.Sprintf("code=%d retryable=%t: %s", e.Code, e.IsRetryable, e.Message)
}

func NewBadRequest(format string, args ...any) error {
	return &AppError{
		Message:     fmt.Sprintf(format, args...),
		Code:        http.StatusBadRequest,
		IsRetryable: false,
	}
}

func NewNotFound(format string, args ...any) error {
	return &AppError{
		Message:     fmt.Sprintf(format, args...),
		Code:        http.StatusNotFound,
		IsRetryable: false,
	}
}

// As lets callers recover the AppError fields:
//
//	var appErr *apperror.AppError
//	if errors.As(err, &appErr) { ... appErr.Code ... }
func As(err error) (*AppError, bool) {
	var appErr *AppError
	if errors.As(err, &appErr) {
		return appErr, true
	}
	return nil, false
}
