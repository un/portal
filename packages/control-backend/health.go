package controlbackend

import (
	"context"
	"strings"
)

const healthOp = "controlbackend.health"

type HealthStatus struct {
	Healthy       bool
	Reachable     bool
	Authenticated bool
	Identity      Identity
	Code          ErrorCode
}

func ProbeHealth(ctx context.Context, validator AuthValidator, token string) (HealthStatus, error) {
	if validator == nil {
		err := NewBackendError(healthOp, ErrorUnknown, "auth validator is required", nil)
		return HealthStatus{Code: err.Code}, err
	}

	token = strings.TrimSpace(token)
	if token == "" {
		err := NewBackendError(healthOp, ErrorAuthInvalidToken, "token is required", nil)
		return HealthStatus{Code: err.Code}, err
	}

	identity, err := validator.ValidateSession(ctx, token)
	if err == nil {
		return HealthStatus{
			Healthy:       true,
			Reachable:     true,
			Authenticated: true,
			Identity:      identity,
			Code:          "",
		}, nil
	}

	wrapped := WrapError(healthOp, err)
	status := HealthStatus{Code: wrapped.Code}
	switch wrapped.Code {
	case ErrorAuthInvalidToken, ErrorAuthExpiredToken, ErrorPolicyDenied:
		status.Reachable = true
		status.Authenticated = false
	default:
		status.Reachable = false
		status.Authenticated = false
	}

	return status, wrapped
}
