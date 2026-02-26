package controlbackend

import (
	"context"
	"errors"
	"fmt"
)

type ErrorCode string

const (
	ErrorAuthInvalidToken ErrorCode = "AUTH_INVALID_TOKEN"
	ErrorAuthExpiredToken ErrorCode = "AUTH_EXPIRED_TOKEN"
	ErrorPolicyDenied     ErrorCode = "POLICY_DENIED"
	ErrorRouteNotFound    ErrorCode = "ROUTE_NOT_FOUND"
	ErrorLeaseExpired     ErrorCode = "LEASE_EXPIRED"
	ErrorConflict         ErrorCode = "CONFLICT"
	ErrorRateLimited      ErrorCode = "RATE_LIMITED"
	ErrorTimeout          ErrorCode = "TIMEOUT"
	ErrorUnavailable      ErrorCode = "UNAVAILABLE"
	ErrorInternal         ErrorCode = "INTERNAL"
	ErrorUnknown          ErrorCode = "UNKNOWN"
)

var allErrorCodes = []ErrorCode{
	ErrorAuthInvalidToken,
	ErrorAuthExpiredToken,
	ErrorPolicyDenied,
	ErrorRouteNotFound,
	ErrorLeaseExpired,
	ErrorConflict,
	ErrorRateLimited,
	ErrorTimeout,
	ErrorUnavailable,
	ErrorInternal,
	ErrorUnknown,
}

type RetryCategory string

const (
	RetryNever     RetryCategory = "NEVER"
	RetryImmediate RetryCategory = "IMMEDIATE"
	RetryBackoff   RetryCategory = "BACKOFF"
)

type BackendError struct {
	Code    ErrorCode
	Op      string
	Message string
	Retry   RetryCategory
	Cause   error
}

func (e *BackendError) Error() string {
	if e == nil {
		return "<nil>"
	}
	if e.Cause != nil {
		return fmt.Sprintf("%s: %s (%s): %v", e.Op, e.Message, e.Code, e.Cause)
	}
	return fmt.Sprintf("%s: %s (%s)", e.Op, e.Message, e.Code)
}

func (e *BackendError) Unwrap() error {
	if e == nil {
		return nil
	}
	return e.Cause
}

func NewBackendError(op string, code ErrorCode, message string, cause error) *BackendError {
	return &BackendError{
		Code:    code,
		Op:      op,
		Message: message,
		Retry:   RetryCategoryForCode(code),
		Cause:   cause,
	}
}

func RetryCategoryForCode(code ErrorCode) RetryCategory {
	switch code {
	case ErrorAuthInvalidToken, ErrorAuthExpiredToken, ErrorPolicyDenied, ErrorRouteNotFound:
		return RetryNever
	case ErrorConflict:
		return RetryImmediate
	case ErrorLeaseExpired, ErrorRateLimited, ErrorTimeout, ErrorUnavailable, ErrorInternal, ErrorUnknown:
		return RetryBackoff
	default:
		return RetryBackoff
	}
}

func WrapError(op string, err error) *BackendError {
	if err == nil {
		return nil
	}

	var backendErr *BackendError
	if errors.As(err, &backendErr) {
		if backendErr.Op == "" {
			backendErr.Op = op
		}
		if backendErr.Retry == "" {
			backendErr.Retry = RetryCategoryForCode(backendErr.Code)
		}
		return backendErr
	}

	if errors.Is(err, context.DeadlineExceeded) {
		return NewBackendError(op, ErrorTimeout, "operation timed out", err)
	}
	if errors.Is(err, context.Canceled) {
		return NewBackendError(op, ErrorUnavailable, "operation canceled", err)
	}

	return NewBackendError(op, ErrorUnknown, "unexpected backend error", err)
}
