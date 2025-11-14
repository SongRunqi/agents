package errors

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestYitianError(t *testing.T) {
	tests := []struct {
		name      string
		err       *YitianError
		wantType  ErrorType
		wantRetry bool
		wantMsg   string
	}{
		{
			name:      "API Error",
			err:       NewAPIError("test api error", nil),
			wantType:  ErrorTypeAPI,
			wantRetry: true,
			wantMsg:   "api_error: test api error",
		},
		{
			name:      "Auth Error",
			err:       NewAuthError("invalid key"),
			wantType:  ErrorTypeAuth,
			wantRetry: false,
			wantMsg:   "auth_error: invalid key",
		},
		{
			name:      "Validation Error",
			err:       NewValidationError("invalid input"),
			wantType:  ErrorTypeValidation,
			wantRetry: false,
			wantMsg:   "validation_error: invalid input",
		},
		{
			name:      "Execution Error",
			err:       NewExecutionError("exec failed", errors.New("command not found")),
			wantType:  ErrorTypeExecution,
			wantRetry: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.err.Type != tt.wantType {
				t.Errorf("Type = %v, want %v", tt.err.Type, tt.wantType)
			}
			if tt.err.Retryable != tt.wantRetry {
				t.Errorf("Retryable = %v, want %v", tt.err.Retryable, tt.wantRetry)
			}
			if tt.wantMsg != "" && tt.err.Error() != tt.wantMsg {
				t.Errorf("Error() = %v, want %v", tt.err.Error(), tt.wantMsg)
			}
		})
	}
}

func TestWithContext(t *testing.T) {
	err := NewAPIError("test", nil)
	err.WithContext("user", "alice").WithContext("operation", "fetch")

	if len(err.Context) != 2 {
		t.Errorf("Context length = %d, want 2", len(err.Context))
	}

	if err.Context["user"] != "alice" {
		t.Errorf("Context[user] = %v, want alice", err.Context["user"])
	}

	if err.Context["operation"] != "fetch" {
		t.Errorf("Context[operation] = %v, want fetch", err.Context["operation"])
	}
}

func TestIsRetryable(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want bool
	}{
		{
			name: "Retryable error",
			err:  NewAPIError("test", nil),
			want: true,
		},
		{
			name: "Non-retryable error",
			err:  NewAuthError("test"),
			want: false,
		},
		{
			name: "Standard error",
			err:  errors.New("standard error"),
			want: false,
		},
		{
			name: "Nil error",
			err:  nil,
			want: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := IsRetryable(tt.err); got != tt.want {
				t.Errorf("IsRetryable() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestGetErrorType(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want ErrorType
	}{
		{
			name: "API error",
			err:  NewAPIError("test", nil),
			want: ErrorTypeAPI,
		},
		{
			name: "Auth error",
			err:  NewAuthError("test"),
			want: ErrorTypeAuth,
		},
		{
			name: "Standard error",
			err:  errors.New("standard"),
			want: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := GetErrorType(tt.err); got != tt.want {
				t.Errorf("GetErrorType() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestRetry(t *testing.T) {
	t.Run("Success on first try", func(t *testing.T) {
		attempts := 0
		err := Retry(context.Background(), DefaultRetryConfig(), func() error {
			attempts++
			return nil
		})

		if err != nil {
			t.Errorf("unexpected error: %v", err)
		}
		if attempts != 1 {
			t.Errorf("attempts = %d, want 1", attempts)
		}
	})

	t.Run("Success after retries", func(t *testing.T) {
		attempts := 0
		err := Retry(context.Background(), DefaultRetryConfig(), func() error {
			attempts++
			if attempts < 3 {
				return NewAPIError("temporary", nil)
			}
			return nil
		})

		if err != nil {
			t.Errorf("unexpected error: %v", err)
		}
		if attempts != 3 {
			t.Errorf("attempts = %d, want 3", attempts)
		}
	})

	t.Run("Non-retryable error stops immediately", func(t *testing.T) {
		attempts := 0
		err := Retry(context.Background(), DefaultRetryConfig(), func() error {
			attempts++
			return NewAuthError("invalid")
		})

		if err == nil {
			t.Error("expected error, got nil")
		}
		if attempts != 1 {
			t.Errorf("attempts = %d, want 1", attempts)
		}
	})

	t.Run("Max retries exceeded", func(t *testing.T) {
		attempts := 0
		cfg := RetryConfig{
			MaxRetries: 2,
			BaseDelay:  10 * time.Millisecond,
			MaxDelay:   100 * time.Millisecond,
			Multiplier: 2.0,
		}

		err := Retry(context.Background(), cfg, func() error {
			attempts++
			return NewAPIError("always fails", nil)
		})

		if err == nil {
			t.Error("expected error, got nil")
		}
		if attempts != 3 { // Initial + 2 retries
			t.Errorf("attempts = %d, want 3", attempts)
		}
	})

	t.Run("Context cancellation", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		attempts := 0

		go func() {
			time.Sleep(50 * time.Millisecond)
			cancel()
		}()

		err := Retry(ctx, DefaultRetryConfig(), func() error {
			attempts++
			time.Sleep(100 * time.Millisecond) // Slow operation
			return NewAPIError("slow", nil)
		})

		if err == nil {
			t.Error("expected error, got nil")
		}
		if !errors.Is(err, context.Canceled) {
			t.Errorf("expected context.Canceled error, got %v", err)
		}
	})
}

func TestRetryWithCallback(t *testing.T) {
	t.Run("Callback is called on retry", func(t *testing.T) {
		attempts := 0
		callbackCalls := 0

		cfg := RetryConfig{
			MaxRetries: 2,
			BaseDelay:  10 * time.Millisecond,
			MaxDelay:   100 * time.Millisecond,
			Multiplier: 2.0,
		}

		err := RetryWithCallback(
			context.Background(),
			cfg,
			func() error {
				attempts++
				if attempts < 3 {
					return NewAPIError("temporary", nil)
				}
				return nil
			},
			func(attempt int, err error) {
				callbackCalls++
				if attempt != callbackCalls {
					t.Errorf("callback attempt = %d, want %d", attempt, callbackCalls)
				}
			},
		)

		if err != nil {
			t.Errorf("unexpected error: %v", err)
		}
		if callbackCalls != 2 {
			t.Errorf("callbackCalls = %d, want 2", callbackCalls)
		}
	})
}
