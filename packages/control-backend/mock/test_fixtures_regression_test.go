package mock

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	controlbackend "github.com/un/portal/packages/control-backend"
	testfixtures "github.com/un/portal/packages/test-fixtures"
)

func TestFixtureAuthRevokedSeedRejectsOriginalToken(t *testing.T) {
	t.Parallel()

	storage := storageFromSeed(t, testfixtures.FailureAuthRevokedControlBackendSeed())

	if _, err := storage.ValidateSession(context.Background(), "token_valid"); err == nil {
		t.Fatalf("expected original token to be rejected after revoke fixture")
	} else {
		var backendErr *controlbackend.BackendError
		if !errors.As(err, &backendErr) || backendErr.Code != controlbackend.ErrorAuthInvalidToken {
			t.Fatalf("expected auth invalid token error, got %v", err)
		}
	}

	identity, err := storage.ValidateSession(context.Background(), "token_rotated")
	if err != nil {
		t.Fatalf("validate rotated token: %v", err)
	}
	if identity.Subject != "subject_a" {
		t.Fatalf("unexpected identity subject for rotated token: %s", identity.Subject)
	}
}

func TestFixtureEnrollmentMisuseSeedPersistsUnenrolledNode(t *testing.T) {
	t.Parallel()

	storage := storageFromSeed(t, testfixtures.FailureEnrollmentMisuseControlBackendSeed())
	snapshot := storage.Snapshot()

	if len(snapshot.Enrollments) != 1 {
		t.Fatalf("expected single enrollment entry, got %d", len(snapshot.Enrollments))
	}
	if snapshot.Enrollments[0].Enrolled {
		t.Fatalf("expected node to remain unenrolled")
	}
}

func TestFixturePolicyRevokeSeedCarriesPolicyAndTokenRevokeEvents(t *testing.T) {
	t.Parallel()

	storage := storageFromSeed(t, testfixtures.PolicyRevokeControlBackendSeed())
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	stream, err := storage.SubscribeFrom(ctx, controlbackend.SubscriptionScope{}, 0)
	if err != nil {
		t.Fatalf("subscribe from fixture history: %v", err)
	}

	foundPolicyChange := false
	foundTokenRevoke := false
	deadline := time.After(250 * time.Millisecond)
loop:
	for !foundPolicyChange || !foundTokenRevoke {
		select {
		case event := <-stream:
			if event.Topic == "policy.change" {
				foundPolicyChange = true
			}
			if event.Topic == "token.revoke" {
				foundTokenRevoke = true
			}
		case <-deadline:
			break loop
		}
	}

	if !foundPolicyChange || !foundTokenRevoke {
		t.Fatalf("expected policy.change and token.revoke fixture events, got policy.change=%t token.revoke=%t", foundPolicyChange, foundTokenRevoke)
	}
}

func TestFixtureStatusDiagnosticsSeedCarriesDeterministicAuditPayload(t *testing.T) {
	t.Parallel()

	storage := storageFromSeed(t, testfixtures.StatusDiagnosticsControlBackendSeed())
	snapshot := storage.Snapshot()

	foundAuditEvent := false
	foundDiagnosticsEvent := false
	for _, event := range snapshot.Events {
		if event.Topic == "audit.event.v1" && strings.Contains(string(event.Payload), "access_token=") {
			foundAuditEvent = true
		}
		if event.Topic == "agent.diagnostics.bundle" && strings.Contains(string(event.Payload), "agent.diagnostics.v1") {
			foundDiagnosticsEvent = true
		}
	}

	if !foundAuditEvent || !foundDiagnosticsEvent {
		t.Fatalf("expected deterministic status/diagnostics fixture events, got audit=%t diagnostics=%t", foundAuditEvent, foundDiagnosticsEvent)
	}
}
