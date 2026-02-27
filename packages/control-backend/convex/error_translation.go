package convex

import (
	"context"
	"errors"
	"strings"

	convexgo "github.com/get-convex/convex-go/convex"
	controlbackend "github.com/un/portal/packages/control-backend"
)

func translateConvexError(op string, err error) error {
	if err == nil {
		return nil
	}

	var backendErr *controlbackend.BackendError
	if errors.As(err, &backendErr) {
		return controlbackend.WrapError(op, backendErr)
	}

	if errors.Is(err, context.DeadlineExceeded) {
		return controlbackend.NewBackendError(op, controlbackend.ErrorTimeout, "operation timed out", err)
	}
	if errors.Is(err, context.Canceled) {
		return controlbackend.NewBackendError(op, controlbackend.ErrorUnavailable, "operation canceled", err)
	}

	var convexErr convexgo.ConvexError
	if errors.As(err, &convexErr) {
		code := mapRemoteCode(convexErr.Data)
		message := strings.TrimSpace(convexErr.Message)
		if message == "" {
			message = "convex operation failed"
		}
		return controlbackend.NewBackendError(op, code, message, err)
	}

	return controlbackend.WrapError(op, err)
}

func mapRemoteCode(data map[string]any) controlbackend.ErrorCode {
	if data == nil {
		return controlbackend.ErrorUnknown
	}

	rawCode, _ := data["code"].(string)
	switch strings.ToUpper(strings.TrimSpace(rawCode)) {
	case string(controlbackend.ErrorAuthInvalidToken):
		return controlbackend.ErrorAuthInvalidToken
	case string(controlbackend.ErrorAuthExpiredToken):
		return controlbackend.ErrorAuthExpiredToken
	case string(controlbackend.ErrorPolicyDenied):
		return controlbackend.ErrorPolicyDenied
	case string(controlbackend.ErrorRouteNotFound):
		return controlbackend.ErrorRouteNotFound
	case string(controlbackend.ErrorLeaseExpired):
		return controlbackend.ErrorLeaseExpired
	case string(controlbackend.ErrorConflict):
		return controlbackend.ErrorConflict
	case string(controlbackend.ErrorRateLimited):
		return controlbackend.ErrorRateLimited
	case string(controlbackend.ErrorTimeout):
		return controlbackend.ErrorTimeout
	case string(controlbackend.ErrorUnavailable):
		return controlbackend.ErrorUnavailable
	case string(controlbackend.ErrorInternal):
		return controlbackend.ErrorInternal
	default:
		return controlbackend.ErrorUnknown
	}
}
