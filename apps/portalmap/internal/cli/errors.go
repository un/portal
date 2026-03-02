package cli

import (
	"errors"
	"fmt"
	"io"
)

const (
	CodeConfigNotFound      = "CONFIG_NOT_FOUND"
	CodeSuffixUnresolved    = "SUFFIX_UNRESOLVED"
	CodeSuffixCollision     = "SUFFIX_COLLISION"
	CodeStateLockTimeout    = "STATE_LOCK_TIMEOUT"
	CodeStateCorrupt        = "STATE_CORRUPT"
	CodePrefixPoolExhausted = "PREFIX_POOL_EXHAUSTED"
	CodeChildBindFailed     = "CHILD_BIND_FAILED"
	CodeEnvNameCollision    = "ENV_NAME_COLLISION"
	CodeUsage               = "USAGE"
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

func WriteError(stderr io.Writer, err error) {
	if err == nil {
		return
	}

	var coded *CodedError
	if errors.As(err, &coded) {
		fmt.Fprintf(stderr, "%s: %s\n", coded.Code, coded.Error())
		return
	}

	fprintf(stderr, "%s: %v\n", CodeUsage, err)
}

func fprintf(w io.Writer, format string, args ...any) {
	_, _ = fmt.Fprintf(w, format, args...)
}
