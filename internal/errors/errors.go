package errors

import (
	"errors"
	"fmt"
)

// ErrorType represents the category of error
type ErrorType string

const (
	ErrorTypeAPI        ErrorType = "api_error"
	ErrorTypeAuth       ErrorType = "auth_error"
	ErrorTypeRateLimit  ErrorType = "rate_limit_error"
	ErrorTypeValidation ErrorType = "validation_error"
	ErrorTypeFileOps    ErrorType = "file_ops_error"
	ErrorTypeExecution  ErrorType = "execution_error"
	ErrorTypeTimeout    ErrorType = "timeout_error"
	ErrorTypeNotFound   ErrorType = "not_found_error"
	ErrorTypePermission ErrorType = "permission_error"
)

// YitianError is a custom error type with additional context
type YitianError struct {
	Type       ErrorType
	Message    string
	Underlying error
	Retryable  bool
	Context    map[string]interface{}
}

func (e *YitianError) Error() string {
	if e.Underlying != nil {
		return fmt.Sprintf("%s: %s: %v", e.Type, e.Message, e.Underlying)
	}
	return fmt.Sprintf("%s: %s", e.Type, e.Message)
}

func (e *YitianError) Unwrap() error {
	return e.Underlying
}

// WithContext adds context to the error
func (e *YitianError) WithContext(key string, value interface{}) *YitianError {
	if e.Context == nil {
		e.Context = make(map[string]interface{})
	}
	e.Context[key] = value
	return e
}

// Constructor functions

// NewAPIError creates an API error
func NewAPIError(msg string, err error) *YitianError {
	return &YitianError{
		Type:       ErrorTypeAPI,
		Message:    msg,
		Underlying: err,
		Retryable:  true,
	}
}

// NewAuthError creates an authentication error
func NewAuthError(msg string) *YitianError {
	return &YitianError{
		Type:      ErrorTypeAuth,
		Message:   msg,
		Retryable: false,
	}
}

// NewRateLimitError creates a rate limit error
func NewRateLimitError(msg string) *YitianError {
	return &YitianError{
		Type:      ErrorTypeRateLimit,
		Message:   msg,
		Retryable: true,
	}
}

// NewValidationError creates a validation error
func NewValidationError(msg string) *YitianError {
	return &YitianError{
		Type:      ErrorTypeValidation,
		Message:   msg,
		Retryable: false,
	}
}

// NewFileOpsError creates a file operations error
func NewFileOpsError(msg string, err error) *YitianError {
	return &YitianError{
		Type:       ErrorTypeFileOps,
		Message:    msg,
		Underlying: err,
		Retryable:  false,
	}
}

// NewExecutionError creates a code execution error
func NewExecutionError(msg string, err error) *YitianError {
	return &YitianError{
		Type:       ErrorTypeExecution,
		Message:    msg,
		Underlying: err,
		Retryable:  true,
	}
}

// NewTimeoutError creates a timeout error
func NewTimeoutError(msg string) *YitianError {
	return &YitianError{
		Type:      ErrorTypeTimeout,
		Message:   msg,
		Retryable: true,
	}
}

// NewNotFoundError creates a not found error
func NewNotFoundError(msg string) *YitianError {
	return &YitianError{
		Type:      ErrorTypeNotFound,
		Message:   msg,
		Retryable: false,
	}
}

// NewPermissionError creates a permission error
func NewPermissionError(msg string) *YitianError {
	return &YitianError{
		Type:      ErrorTypePermission,
		Message:   msg,
		Retryable: false,
	}
}

// Helper functions

// IsRetryable checks if an error is retryable
func IsRetryable(err error) bool {
	var yitianErr *YitianError
	if errors.As(err, &yitianErr) {
		return yitianErr.Retryable
	}
	return false
}

// GetErrorType returns the error type if it's a YitianError
func GetErrorType(err error) ErrorType {
	var yitianErr *YitianError
	if errors.As(err, &yitianErr) {
		return yitianErr.Type
	}
	return ""
}

// GetContext returns error context if available
func GetContext(err error) map[string]interface{} {
	var yitianErr *YitianError
	if errors.As(err, &yitianErr) {
		return yitianErr.Context
	}
	return nil
}
