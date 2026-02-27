package convexclient

import (
	"errors"
	"fmt"
)

type ErrorCode string

const (
	ErrorAuthInvalidToken ErrorCode = "AUTH_INVALID_TOKEN"
	ErrorPolicyDenied     ErrorCode = "POLICY_DENIED"
	ErrorRouteNotFound    ErrorCode = "ROUTE_NOT_FOUND"
	ErrorLeaseExpired     ErrorCode = "LEASE_EXPIRED"
	ErrorUnavailable      ErrorCode = "UNAVAILABLE"
	ErrorUnknown          ErrorCode = "UNKNOWN"
)

type Error struct {
	Code    ErrorCode
	Message string
	Cause   error
}

func (e *Error) Error() string {
	if e == nil {
		return "<nil>"
	}
	if e.Cause != nil {
		return fmt.Sprintf("%s: %s (%v)", e.Code, e.Message, e.Cause)
	}
	return fmt.Sprintf("%s: %s", e.Code, e.Message)
}

func (e *Error) Unwrap() error {
	if e == nil {
		return nil
	}
	return e.Cause
}

func NewError(code ErrorCode, message string, cause error) *Error {
	return &Error{Code: code, Message: message, Cause: cause}
}

func mapErr(err error) error {
	if err == nil {
		return nil
	}

	var clientErr *Error
	if errors.As(err, &clientErr) {
		return clientErr
	}

	return NewError(ErrorUnknown, "transport failure", err)
}
