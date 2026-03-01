package controlbackend

import (
	"context"
	"errors"
	"testing"
)

type stubAuthValidator struct {
	validateSession func(ctx context.Context, token string) (Identity, error)
}

func (s stubAuthValidator) ValidateSession(ctx context.Context, token string) (Identity, error) {
	return s.validateSession(ctx, token)
}

func TestProbeHealthHealthy(t *testing.T) {
	t.Parallel()

	expected := Identity{OrgID: "org_01", Subject: "subject_01", NodeID: "node_01"}
	status, err := ProbeHealth(context.Background(), stubAuthValidator{validateSession: func(_ context.Context, token string) (Identity, error) {
		if token != "token_valid" {
			t.Fatalf("unexpected token: %q", token)
		}
		return expected, nil
	}}, "token_valid")
	if err != nil {
		t.Fatalf("probe health failed: %v", err)
	}
	if !status.Healthy || !status.Reachable || !status.Authenticated {
		t.Fatalf("expected healthy+reachable+authenticated=true, got %+v", status)
	}
	if status.Identity != expected {
		t.Fatalf("unexpected identity: %+v", status.Identity)
	}
}

func TestProbeHealthAuthFailureIsReachable(t *testing.T) {
	t.Parallel()

	status, err := ProbeHealth(context.Background(), stubAuthValidator{validateSession: func(_ context.Context, _ string) (Identity, error) {
		return Identity{}, NewBackendError("mock.validateSession", ErrorAuthInvalidToken, "invalid token", nil)
	}}, "token_invalid")
	if err == nil {
		t.Fatalf("expected auth error")
	}
	var backendErr *BackendError
	if !errors.As(err, &backendErr) {
		t.Fatalf("expected backend error, got %v", err)
	}
	if backendErr.Code != ErrorAuthInvalidToken {
		t.Fatalf("expected auth invalid code, got %s", backendErr.Code)
	}
	if status.Reachable != true || status.Authenticated != false || status.Healthy {
		t.Fatalf("unexpected status for auth failure: %+v", status)
	}
}

func TestProbeHealthTransportFailureIsNotReachable(t *testing.T) {
	t.Parallel()

	status, err := ProbeHealth(context.Background(), stubAuthValidator{validateSession: func(_ context.Context, _ string) (Identity, error) {
		return Identity{}, context.DeadlineExceeded
	}}, "token_any")
	if err == nil {
		t.Fatalf("expected transport error")
	}
	var backendErr *BackendError
	if !errors.As(err, &backendErr) {
		t.Fatalf("expected backend error, got %v", err)
	}
	if backendErr.Code != ErrorTimeout {
		t.Fatalf("expected timeout code, got %s", backendErr.Code)
	}
	if status.Reachable || status.Authenticated || status.Healthy {
		t.Fatalf("expected unhealthy transport status, got %+v", status)
	}
}

func TestProbeHealthValidationErrors(t *testing.T) {
	t.Parallel()

	if _, err := ProbeHealth(context.Background(), nil, "token_any"); err == nil {
		t.Fatalf("expected nil-validator error")
	}
	if _, err := ProbeHealth(context.Background(), stubAuthValidator{validateSession: func(_ context.Context, _ string) (Identity, error) {
		return Identity{}, nil
	}}, "   "); err == nil {
		t.Fatalf("expected empty-token error")
	}
}
