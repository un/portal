package cmd

import (
	"errors"
	"fmt"

	controlbackend "github.com/un/portal/packages/control-backend"
)

const (
	ExitCodeSuccess     = 0
	ExitCodeFailure     = 1
	ExitCodeUsage       = 2
	ExitCodeAuth        = 3
	ExitCodeConflict    = 4
	ExitCodeUnavailable = 5
	ExitCodePreflight   = 6
)

type commandError struct {
	Message  string
	ExitCode int
	Cause    error
}

func (e *commandError) Error() string {
	if e == nil {
		return "<nil>"
	}
	if e.Cause == nil {
		return e.Message
	}
	if e.Message == "" {
		return e.Cause.Error()
	}
	return fmt.Sprintf("%s: %v", e.Message, e.Cause)
}

func (e *commandError) Unwrap() error {
	if e == nil {
		return nil
	}
	return e.Cause
}

func newCommandError(message string, code int, cause error) error {
	return &commandError{Message: message, ExitCode: code, Cause: cause}
}

func classifyExitCode(err error) int {
	if err == nil {
		return ExitCodeSuccess
	}

	var cmdErr *commandError
	if errors.As(err, &cmdErr) {
		if cmdErr.ExitCode > 0 {
			return cmdErr.ExitCode
		}
	}

	if errors.Is(err, errUsage) {
		return ExitCodeUsage
	}

	var backendErr *controlbackend.BackendError
	if errors.As(err, &backendErr) {
		switch backendErr.Code {
		case controlbackend.ErrorAuthInvalidToken, controlbackend.ErrorAuthExpiredToken:
			return ExitCodeAuth
		case controlbackend.ErrorConflict:
			return ExitCodeConflict
		case controlbackend.ErrorUnavailable, controlbackend.ErrorTimeout:
			return ExitCodeUnavailable
		default:
			return ExitCodeFailure
		}
	}

	return ExitCodeFailure
}
