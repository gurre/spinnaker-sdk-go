package spinnaker

import (
	"errors"
	"testing"
)

func TestErrorCode_String(t *testing.T) {
	tests := []struct {
		code ErrorCode
		want string
	}{
		{ErrCodeSuccess, "SUCCESS"},
		{ErrCodeError, "ERROR"},
		{ErrCodeNotInitialized, "NOT_INITIALIZED"},
		{ErrCodeNotImplemented, "NOT_IMPLEMENTED"},
		{ErrCodeResourceInUse, "RESOURCE_IN_USE"},
		{ErrCodeAccessDenied, "ACCESS_DENIED"},
		{ErrCodeInvalidHandle, "INVALID_HANDLE"},
		{ErrCodeInvalidID, "INVALID_ID"},
		{ErrCodeNoData, "NO_DATA"},
		{ErrCodeInvalidParam, "INVALID_PARAMETER"},
		{ErrCodeIO, "IO"},
		{ErrCodeTimeout, "TIMEOUT"},
		{ErrCodeAbort, "ABORT"},
		{ErrCodeInvalidBuffer, "INVALID_BUFFER"},
		{ErrCodeNotAvailable, "NOT_AVAILABLE"},
		{ErrCodeInvalidIndex, "INVALID_INDEX"},
		{ErrorCode(-9999), "UNKNOWN(-9999)"},
	}

	for _, tt := range tests {
		t.Run(tt.want, func(t *testing.T) {
			if got := tt.code.String(); got != tt.want {
				t.Errorf("ErrorCode(%d).String() = %q, want %q", tt.code, got, tt.want)
			}
		})
	}
}

func TestError_Error(t *testing.T) {
	tests := []struct {
		name string
		err  *Error
		want string
	}{
		{
			name: "with context",
			err:  &Error{Code: ErrCodeTimeout, Context: "NextImage"},
			want: "spinnaker: NextImage: TIMEOUT",
		},
		{
			name: "without context",
			err:  &Error{Code: ErrCodeNotInitialized, Context: ""},
			want: "spinnaker: NOT_INITIALIZED",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.err.Error(); got != tt.want {
				t.Errorf("Error.Error() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestError_Is(t *testing.T) {
	timeout1 := &Error{Code: ErrCodeTimeout, Context: "first"}
	timeout2 := &Error{Code: ErrCodeTimeout, Context: "second"}
	notInit := &Error{Code: ErrCodeNotInitialized, Context: "other"}

	if !timeout1.Is(timeout2) {
		t.Error("timeout errors with same code should match")
	}

	if timeout1.Is(notInit) {
		t.Error("errors with different codes should not match")
	}

	if timeout1.Is(errors.New("unrelated")) {
		t.Error("should not match non-Error types")
	}
}

func TestIsTimeout(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want bool
	}{
		{
			name: "timeout error",
			err:  &Error{Code: ErrCodeTimeout},
			want: true,
		},
		{
			name: "other spinnaker error",
			err:  &Error{Code: ErrCodeNoData},
			want: false,
		},
		{
			name: "standard error",
			err:  errors.New("timeout"),
			want: false,
		},
		{
			name: "nil error",
			err:  nil,
			want: false,
		},
		{
			name: "sentinel error",
			err:  ErrCameraNotFound,
			want: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := IsTimeout(tt.err); got != tt.want {
				t.Errorf("IsTimeout() = %v, want %v", got, tt.want)
			}
		})
	}
}
