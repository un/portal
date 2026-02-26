package relay

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	controlbackend "github.com/remcode/l4-tunnel/packages/control-backend"
	"github.com/remcode/l4-tunnel/packages/control-backend/mock"
)

func TestAuthHandshakeValidSession(t *testing.T) {
	t.Parallel()

	storage, err := mock.NewStorageFromFixture(mock.Fixture{
		Identities: []mock.IdentityFixture{
			{
				Token: "token_valid",
				Identity: controlbackend.Identity{
					OrgID:   "org_01",
					NodeID:  "node_01",
					Subject: "subject_a",
				},
			},
		},
	})
	if err != nil {
		t.Fatalf("new storage: %v", err)
	}

	handshake := NewAuthHandshake(storage)
	handshake.now = func() time.Time { return time.Unix(100, 0) }
	handshake.random = strings.NewReader("abcdefghijklmnop")

	session, err := handshake.Authenticate(context.Background(), AuthRequest{
		Token:           "token_valid",
		RequestedOrgID:  "org_01",
		RequestedNodeID: "node_01",
	})
	if err != nil {
		t.Fatalf("authenticate: %v", err)
	}

	if session.SessionID == "" {
		t.Fatalf("session id must be set")
	}
	if session.TenantID != "org_01" {
		t.Fatalf("expected tenant org_01, got %q", session.TenantID)
	}
	if session.Identity.Subject != "subject_a" {
		t.Fatalf("expected subject_a, got %q", session.Identity.Subject)
	}
}

func TestAuthHandshakeInvalidToken(t *testing.T) {
	t.Parallel()

	storage := mock.NewStorage()
	handshake := NewAuthHandshake(storage)

	_, err := handshake.Authenticate(context.Background(), AuthRequest{Token: "nope"})
	if err == nil {
		t.Fatalf("expected auth error")
	}
}

func TestAuthHandshakeTenantScopeMismatch(t *testing.T) {
	t.Parallel()

	storage, err := mock.NewStorageFromFixture(mock.Fixture{
		Identities: []mock.IdentityFixture{{
			Token:    "token_valid",
			Identity: controlbackend.Identity{OrgID: "org_01", NodeID: "node_01", Subject: "subject_a"},
		}},
	})
	if err != nil {
		t.Fatalf("new storage: %v", err)
	}

	handshake := NewAuthHandshake(storage)
	_, err = handshake.Authenticate(context.Background(), AuthRequest{
		Token:          "token_valid",
		RequestedOrgID: "org_02",
	})
	if !errors.Is(err, ErrTenantScopeMismatch) {
		t.Fatalf("expected tenant scope mismatch, got %v", err)
	}
}

func TestAuthHandshakeNodeScopeMismatch(t *testing.T) {
	t.Parallel()

	storage, err := mock.NewStorageFromFixture(mock.Fixture{
		Identities: []mock.IdentityFixture{{
			Token:    "token_valid",
			Identity: controlbackend.Identity{OrgID: "org_01", NodeID: "node_01", Subject: "subject_a"},
		}},
	})
	if err != nil {
		t.Fatalf("new storage: %v", err)
	}

	handshake := NewAuthHandshake(storage)
	_, err = handshake.Authenticate(context.Background(), AuthRequest{
		Token:           "token_valid",
		RequestedOrgID:  "org_01",
		RequestedNodeID: "node_02",
	})
	if !errors.Is(err, ErrNodeScopeMismatch) {
		t.Fatalf("expected node scope mismatch, got %v", err)
	}
}
