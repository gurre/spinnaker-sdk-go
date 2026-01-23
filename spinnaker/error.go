// Package spinnaker provides a Go client for the FLIR/Teledyne Spinnaker SDK.
package spinnaker

import (
	"errors"
	"fmt"

	"github.com/gurre/spinnaker-sdk-go/internal/capi"
)

// ErrorCode represents a Spinnaker SDK error code.
type ErrorCode int32

// Error codes from the Spinnaker SDK.
const (
	ErrCodeSuccess        ErrorCode = 0
	ErrCodeError          ErrorCode = -1001
	ErrCodeNotInitialized ErrorCode = -1002
	ErrCodeNotImplemented ErrorCode = -1003
	ErrCodeResourceInUse  ErrorCode = -1004
	ErrCodeAccessDenied   ErrorCode = -1005
	ErrCodeInvalidHandle  ErrorCode = -1006
	ErrCodeInvalidID      ErrorCode = -1007
	ErrCodeNoData         ErrorCode = -1008
	ErrCodeInvalidParam   ErrorCode = -1009
	ErrCodeIO             ErrorCode = -1010
	ErrCodeTimeout        ErrorCode = -1011
	ErrCodeAbort          ErrorCode = -1012
	ErrCodeInvalidBuffer  ErrorCode = -1013
	ErrCodeNotAvailable   ErrorCode = -1014
	ErrCodeInvalidIndex   ErrorCode = -1017
)

// String returns the error code name.
func (c ErrorCode) String() string {
	switch c {
	case ErrCodeSuccess:
		return "SUCCESS"
	case ErrCodeError:
		return "ERROR"
	case ErrCodeNotInitialized:
		return "NOT_INITIALIZED"
	case ErrCodeNotImplemented:
		return "NOT_IMPLEMENTED"
	case ErrCodeResourceInUse:
		return "RESOURCE_IN_USE"
	case ErrCodeAccessDenied:
		return "ACCESS_DENIED"
	case ErrCodeInvalidHandle:
		return "INVALID_HANDLE"
	case ErrCodeInvalidID:
		return "INVALID_ID"
	case ErrCodeNoData:
		return "NO_DATA"
	case ErrCodeInvalidParam:
		return "INVALID_PARAMETER"
	case ErrCodeIO:
		return "IO"
	case ErrCodeTimeout:
		return "TIMEOUT"
	case ErrCodeAbort:
		return "ABORT"
	case ErrCodeInvalidBuffer:
		return "INVALID_BUFFER"
	case ErrCodeNotAvailable:
		return "NOT_AVAILABLE"
	case ErrCodeInvalidIndex:
		return "INVALID_INDEX"
	default:
		return fmt.Sprintf("UNKNOWN(%d)", c)
	}
}

// Error represents a Spinnaker SDK error.
type Error struct {
	Code    ErrorCode
	Context string
}

// Error implements the error interface.
func (e *Error) Error() string {
	if e.Context != "" {
		return fmt.Sprintf("spinnaker: %s: %s", e.Context, e.Code)
	}
	return fmt.Sprintf("spinnaker: %s", e.Code)
}

// Is implements errors.Is for matching error codes.
func (e *Error) Is(target error) bool {
	var spinErr *Error
	if errors.As(target, &spinErr) {
		return e.Code == spinErr.Code
	}
	return false
}

// Sentinel errors for common conditions.
var (
	ErrCameraNotFound   = errors.New("spinnaker: camera not found")
	ErrNodeNotFound     = errors.New("spinnaker: node not found")
	ErrAlreadyClosed    = errors.New("spinnaker: resource already closed")
	ErrNotStreaming     = errors.New("spinnaker: camera not streaming")
	ErrNotInitialized   = errors.New("spinnaker: camera not initialized")
	ErrImageIncomplete  = errors.New("spinnaker: image incomplete")
	ErrInvalidNodeType  = errors.New("spinnaker: invalid node type for operation")
	ErrNodeNotReadable  = errors.New("spinnaker: node not readable")
	ErrNodeNotWritable  = errors.New("spinnaker: node not writable")
	ErrNodeNotAvailable = errors.New("spinnaker: node not available")
)

// newError creates a new Error from a Spinnaker error code.
func newError(code capi.SpinError, context string) error {
	if code == capi.ErrSuccess {
		return nil
	}
	return &Error{
		Code:    ErrorCode(code),
		Context: context,
	}
}

// checkErr converts a capi.SpinError to a Go error.
// Returns nil if the error code is success.
func checkErr(err capi.SpinError, context string) error {
	return newError(err, context)
}

// IsTimeout returns true if the error is a timeout error.
func IsTimeout(err error) bool {
	var spinErr *Error
	if errors.As(err, &spinErr) {
		return spinErr.Code == ErrCodeTimeout
	}
	return false
}

// IsNoData returns true if the error is a no data error.
// This can occur when the camera buffer is not ready.
func IsNoData(err error) bool {
	var spinErr *Error
	if errors.As(err, &spinErr) {
		return spinErr.Code == ErrCodeNoData
	}
	return false
}

// IsResourceInUse returns true if the error indicates a resource is in use.
// This can occur when trying to begin acquisition before previous cleanup completes.
func IsResourceInUse(err error) bool {
	var spinErr *Error
	if errors.As(err, &spinErr) {
		return spinErr.Code == ErrCodeResourceInUse
	}
	return false
}

// IsNotAvailable returns true if the error indicates a resource is not available.
func IsNotAvailable(err error) bool {
	var spinErr *Error
	if errors.As(err, &spinErr) {
		return spinErr.Code == ErrCodeNotAvailable
	}
	return false
}

// IsTransientAcquisitionError returns true if the error is a transient condition
// that may succeed on retry (NO_DATA, RESOURCE_IN_USE, NOT_AVAILABLE).
// These errors commonly occur when restarting acquisition after long exposures.
func IsTransientAcquisitionError(err error) bool {
	return IsNoData(err) || IsResourceInUse(err) || IsNotAvailable(err)
}
