package convex

import (
	"context"
	"errors"
	"testing"

	convexgo "github.com/get-convex/convex-go/convex"
	controlbackend "github.com/un/portal/packages/control-backend"
)

func TestTranslateConvexErrorMapsCodeFromConvexErrorData(t *testing.T) {
	t.Parallel()

	err := translateConvexError("convex.getRoute", convexgo.ConvexError{
		Message: "route missing",
		Data: map[string]any{
			"code": "ROUTE_NOT_FOUND",
		},
	})

	var backendErr *controlbackend.BackendError
	if !errors.As(err, &backendErr) {
		t.Fatalf("expected backend error, got %v", err)
	}
	if backendErr.Code != controlbackend.ErrorRouteNotFound {
		t.Fatalf("expected route-not-found, got %s", backendErr.Code)
	}
	if backendErr.Retry != controlbackend.RetryNever {
		t.Fatalf("expected retry never, got %s", backendErr.Retry)
	}
}

func TestTranslateConvexErrorPreservesTypedBackendErrors(t *testing.T) {
	t.Parallel()

	base := controlbackend.NewBackendError("convex.source", controlbackend.ErrorPolicyDenied, "denied", nil)
	err := translateConvexError("convex.getPolicy", base)

	var backendErr *controlbackend.BackendError
	if !errors.As(err, &backendErr) {
		t.Fatalf("expected backend error, got %v", err)
	}
	if backendErr.Code != controlbackend.ErrorPolicyDenied {
		t.Fatalf("expected policy denied, got %s", backendErr.Code)
	}
}

func TestTranslateConvexErrorMapsDeadlineExceeded(t *testing.T) {
	t.Parallel()

	err := translateConvexError("convex.query", context.DeadlineExceeded)

	var backendErr *controlbackend.BackendError
	if !errors.As(err, &backendErr) {
		t.Fatalf("expected backend error, got %v", err)
	}
	if backendErr.Code != controlbackend.ErrorTimeout {
		t.Fatalf("expected timeout code, got %s", backendErr.Code)
	}
}
