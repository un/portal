package convex

import (
	"context"
	"strings"

	controlbackend "github.com/remcode/l4-tunnel/packages/control-backend"
)

type AuthMembershipStore interface {
	ValidateSession(ctx context.Context, token string) (controlbackend.Identity, error)
	HasMembership(ctx context.Context, orgID, subject string) (bool, error)
}

type MembershipAuthorizer struct {
	store AuthMembershipStore
}

func NewMembershipAuthorizer(store AuthMembershipStore) MembershipAuthorizer {
	return MembershipAuthorizer{store: store}
}

func (a MembershipAuthorizer) RequireTokenMembership(ctx context.Context, token, orgID string) (controlbackend.Identity, error) {
	identity, err := a.store.ValidateSession(ctx, token)
	if err != nil {
		return controlbackend.Identity{}, err
	}

	if err := a.RequireIdentityMembership(ctx, identity, orgID); err != nil {
		return controlbackend.Identity{}, err
	}

	return identity, nil
}

func (a MembershipAuthorizer) RequireIdentityMembership(ctx context.Context, identity controlbackend.Identity, orgID string) error {
	normalizedOrgID := strings.ToLower(strings.TrimSpace(orgID))
	if normalizedOrgID == "" {
		return controlbackend.NewBackendError("convex.requireMembership", controlbackend.ErrorPolicyDenied, "org_id is required", nil)
	}

	if identity.OrgID != normalizedOrgID {
		return controlbackend.NewBackendError("convex.requireMembership", controlbackend.ErrorPolicyDenied, "cross-tenant access denied", nil)
	}

	allowed, err := a.store.HasMembership(ctx, normalizedOrgID, strings.ToLower(strings.TrimSpace(identity.Subject)))
	if err != nil {
		return controlbackend.WrapError("convex.requireMembership", err)
	}
	if !allowed {
		return controlbackend.NewBackendError("convex.requireMembership", controlbackend.ErrorPolicyDenied, "membership not found", nil)
	}

	return nil
}
