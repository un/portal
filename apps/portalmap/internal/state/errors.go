package state

import (
	"errors"
	"fmt"
)

const (
	CodeStateLockTimeout = "STATE_LOCK_TIMEOUT"
	CodeStateCorrupt     = "STATE_CORRUPT"
)

type CodedError struct {
	Code    string
	Message string
	Cause   error
}

func (e *CodedError) Error() string {
	if e.Cause == nil {
		return e.Message
	}
	return fmt.Sprintf("%s: %v", e.Message, e.Cause)
}

func (e *CodedError) Unwrap() error {
	return e.Cause
}

func NewCodedError(code string, message string, cause error) *CodedError {
	return &CodedError{Code: code, Message: message, Cause: cause}
}

func ErrorCode(err error) string {
	if err == nil {
		return ""
	}
	var coded *CodedError
	if errors.As(err, &coded) {
		return coded.Code
	}
	return ""
}
