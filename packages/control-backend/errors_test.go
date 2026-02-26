package controlbackend

import (
	"context"
	"errors"
	"testing"
)

func TestRetryCategoryForCodeIsDefinedForAllCodes(t *testing.T) {
	t.Parallel()

	for _, code := range allErrorCodes {
		retry := RetryCategoryForCode(code)
		if retry == "" {
			t.Fatalf("missing retry category for code %s", code)
		}
	}
}

func TestWrapErrorMapsContextDeadlineToTimeout(t *testing.T) {
	t.Parallel()

	wrapped := WrapError("query.route", context.DeadlineExceeded)
	if wrapped.Code != ErrorTimeout {
		t.Fatalf("expected timeout code, got %s", wrapped.Code)
	}
	if wrapped.Retry != RetryBackoff {
		t.Fatalf("expected backoff retry, got %s", wrapped.Retry)
	}
}

func TestWrapErrorPreservesBackendError(t *testing.T) {
	t.Parallel()

	original := NewBackendError("", ErrorPolicyDenied, "policy denied", errors.New("deny"))
	wrapped := WrapError("policy.read", original)

	if wrapped.Code != ErrorPolicyDenied {
		t.Fatalf("expected policy denied code, got %s", wrapped.Code)
	}
	if wrapped.Op != "policy.read" {
		t.Fatalf("expected op policy.read, got %s", wrapped.Op)
	}
	if !errors.Is(wrapped, original.Cause) {
		t.Fatalf("expected wrapped error to preserve cause")
	}
}

func TestNewBackendErrorSetsRetryCategory(t *testing.T) {
	t.Parallel()

	err := NewBackendError("auth.validate", ErrorAuthInvalidToken, "invalid token", nil)
	if err.Retry != RetryNever {
		t.Fatalf("expected fail-fast retry category, got %s", err.Retry)
	}
}
