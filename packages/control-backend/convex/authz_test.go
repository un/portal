package convex

import (
	"context"
	"errors"
	"testing"

	controlbackend "github.com/remcode/l4-tunnel/packages/control-backend"
)

type fakeAuthMembershipStore struct {
	identity  controlbackend.Identity
	validErr  error
	member    bool
	memberErr error
}

func (f fakeAuthMembershipStore) ValidateSession(_ context.Context, _ string) (controlbackend.Identity, error) {
	if f.validErr != nil {
		return controlbackend.Identity{}, f.validErr
	}
	return f.identity, nil
}

func (f fakeAuthMembershipStore) HasMembership(_ context.Context, _ string, _ string) (bool, error) {
	if f.memberErr != nil {
		return false, f.memberErr
	}
	return f.member, nil
}

func TestRequireIdentityMembershipDeniesCrossTenant(t *testing.T) {
	t.Parallel()

	authz := NewMembershipAuthorizer(fakeAuthMembershipStore{member: true})
	err := authz.RequireIdentityMembership(context.Background(), controlbackend.Identity{OrgID: "org_b", Subject: "subject_a"}, "org_a")

	var backendErr *controlbackend.BackendError
	if !errors.As(err, &backendErr) {
		t.Fatalf("expected backend error, got %v", err)
	}
	if backendErr.Code != controlbackend.ErrorPolicyDenied {
		t.Fatalf("expected policy denied, got %s", backendErr.Code)
	}
}

func TestRequireIdentityMembershipDeniesMissingMembership(t *testing.T) {
	t.Parallel()

	authz := NewMembershipAuthorizer(fakeAuthMembershipStore{member: false})
	err := authz.RequireIdentityMembership(context.Background(), controlbackend.Identity{OrgID: "org_a", Subject: "subject_a"}, "org_a")

	var backendErr *controlbackend.BackendError
	if !errors.As(err, &backendErr) {
		t.Fatalf("expected backend error, got %v", err)
	}
	if backendErr.Code != controlbackend.ErrorPolicyDenied {
		t.Fatalf("expected policy denied, got %s", backendErr.Code)
	}
}

func TestRequireTokenMembershipAllowsMember(t *testing.T) {
	t.Parallel()

	authz := NewMembershipAuthorizer(fakeAuthMembershipStore{
		identity: controlbackend.Identity{OrgID: "org_a", Subject: "subject_a"},
		member:   true,
	})

	identity, err := authz.RequireTokenMembership(context.Background(), "token-valid", "org_a")
	if err != nil {
		t.Fatalf("expected membership allow, got %v", err)
	}

	if identity.Subject != "subject_a" {
		t.Fatalf("unexpected subject: %s", identity.Subject)
	}
}
