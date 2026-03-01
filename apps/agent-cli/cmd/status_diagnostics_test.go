package cmd

import (
	"bytes"
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/un/portal/apps/agent-cli/internal/auth"
	"github.com/un/portal/apps/agent-cli/internal/credentials"
	"github.com/un/portal/apps/agent-cli/internal/enroll"
	runtimepkg "github.com/un/portal/apps/agent-cli/internal/runtime"
	controlbackend "github.com/un/portal/packages/control-backend"
	backendruntime "github.com/un/portal/packages/control-backend/runtime"
)

type statusBackend struct{}

func (b *statusBackend) ValidateSession(_ context.Context, token string) (controlbackend.Identity, error) {
	if strings.TrimSpace(token) == "" {
		return controlbackend.Identity{}, controlbackend.NewBackendError("controlbackend.health", controlbackend.ErrorAuthInvalidToken, "missing token", nil)
	}
	return controlbackend.Identity{OrgID: "org-1", Subject: "backend", NodeID: "node-1"}, nil
}

func (b *statusBackend) ListActivePorts(_ context.Context, _ controlbackend.SubscriptionScope) ([]controlbackend.ActivePort, error) {
	return []controlbackend.ActivePort{{
		Key:        controlbackend.RouteKey{OrgID: "org-1", NetworkID: "net-1", ServerNodeID: "node-1", RemotePort: 7000},
		Advertiser: "node-1",
		LeaseID:    "lease-1",
	}}, nil
}

func (b *statusBackend) UpsertActivePort(_ context.Context, _ controlbackend.ActivePort) error {
	return nil
}

func (b *statusBackend) DeleteActivePort(_ context.Context, _ controlbackend.RouteKey, _ string) error {
	return nil
}

func newStatusDeps(t *testing.T) Deps {
	t.Helper()
	store := credentials.NewMemoryStore()
	if err := auth.SaveSession(context.Background(), store, auth.Session{
		AccessToken:  "access-1",
		RefreshToken: "refresh-1",
		Identity:     controlbackend.Identity{OrgID: "org-1", Subject: "user-1", NodeID: "node-client-1"},
	}); err != nil {
		t.Fatalf("seed session: %v", err)
	}
	if err := enroll.SaveIdentity(context.Background(), store, enroll.NodeIdentity{NodeID: "node-1", OrgID: "org-1", NetworkID: "net-1"}); err != nil {
		t.Fatalf("seed identity: %v", err)
	}
	health := runtimepkg.DefaultRuntimeHealth("client")
	health.ConnectionState = string(controlbackend.StateActive)
	health.Backend.Ready = true
	health.Backend.Degraded = false
	health.Binds.Ready = true
	health.Binds.Degraded = true
	health.Binds.ConflictCount = 1
	health.Subscription.Ready = true
	health.Subscription.Degraded = false
	health.LastCursor = "11"
	if err := runtimepkg.SaveRuntimeHealth(context.Background(), store, health); err != nil {
		t.Fatalf("seed runtime health: %v", err)
	}

	return Deps{
		CredentialStore: store,
		AuthProvider:    &staticAuthProvider{},
		ControlBackend:  &statusBackend{},
		BackendConfig: backendruntime.Config{
			Mode:         backendruntime.ModeLive,
			Endpoint:     "https://control.example?token=secret",
			ControlToken: "control-secret-token",
		},
		AgentMode: "client",
		RelayURL:  "wss://relay.example?secret=1",
	}
}

func TestStatusJSONSchema(t *testing.T) {
	deps := newStatusDeps(t)
	var out bytes.Buffer
	var errOut bytes.Buffer

	code := Execute(context.Background(), []string{"status", "--format", "json"}, &out, &errOut, deps)
	if code != ExitCodeSuccess {
		t.Fatalf("expected success, got code=%d stderr=%q", code, errOut.String())
	}

	var decoded statusOutput
	if err := json.Unmarshal(out.Bytes(), &decoded); err != nil {
		t.Fatalf("decode status json: %v", err)
	}

	if decoded.SchemaVersion != statusSchemaVersion {
		t.Fatalf("unexpected schema version: %q", decoded.SchemaVersion)
	}
	if decoded.ControlBackend.Endpoint != "https://control.example" {
		t.Fatalf("expected sanitized endpoint, got %q", decoded.ControlBackend.Endpoint)
	}
	if decoded.Mappings.ActivePorts != 1 {
		t.Fatalf("expected active mapping count 1, got %d", decoded.Mappings.ActivePorts)
	}
	if decoded.Runtime.ConnectionState != string(controlbackend.StateActive) {
		t.Fatalf("expected runtime connection state ACTIVE, got %q", decoded.Runtime.ConnectionState)
	}
	if decoded.Mappings.Conflicts != 1 {
		t.Fatalf("expected mapping conflicts from runtime health, got %d", decoded.Mappings.Conflicts)
	}
}

func TestDiagnosticsJSONRedactsSecretsByDefault(t *testing.T) {
	deps := newStatusDeps(t)
	var out bytes.Buffer
	var errOut bytes.Buffer

	code := Execute(context.Background(), []string{"diagnostics", "--format", "json"}, &out, &errOut, deps)
	if code != ExitCodeSuccess {
		t.Fatalf("expected success, got code=%d stderr=%q", code, errOut.String())
	}

	var decoded diagnosticsOutput
	if err := json.Unmarshal(out.Bytes(), &decoded); err != nil {
		t.Fatalf("decode diagnostics json: %v", err)
	}

	if decoded.SchemaVersion != diagnosticsSchemaVersion {
		t.Fatalf("unexpected schema version: %q", decoded.SchemaVersion)
	}
	if value := decoded.Config.Fingerprints["control_backend_token"]; !strings.HasPrefix(value, "sha256:") {
		t.Fatalf("expected hashed control token fingerprint, got %q", value)
	}
	if strings.Contains(out.String(), "control-secret-token") {
		t.Fatalf("expected diagnostics output to redact raw token")
	}
}

func TestDiagnosticsUnsafeNoRedactStillMasksTokens(t *testing.T) {
	deps := newStatusDeps(t)
	var out bytes.Buffer
	var errOut bytes.Buffer

	code := Execute(context.Background(), []string{"diagnostics", "--format", "json", "--unsafe-no-redact"}, &out, &errOut, deps)
	if code != ExitCodeSuccess {
		t.Fatalf("expected success, got code=%d stderr=%q", code, errOut.String())
	}

	if strings.Contains(out.String(), "control-secret-token") {
		t.Fatalf("expected diagnostics output to redact raw token when unsafe-no-redact is set")
	}

	var decoded diagnosticsOutput
	if err := json.Unmarshal(out.Bytes(), &decoded); err != nil {
		t.Fatalf("decode diagnostics json: %v", err)
	}

	foundWarning := false
	for _, event := range decoded.RecentEvents {
		if event.Event == "unsafe-no-redact.ignored" {
			foundWarning = true
			break
		}
	}
	if !foundWarning {
		t.Fatalf("expected diagnostics warning event when unsafe-no-redact is used")
	}
}

func TestProbeReadinessPassesWithHealthyDeps(t *testing.T) {
	deps := newStatusDeps(t)
	var out bytes.Buffer
	var errOut bytes.Buffer

	code := Execute(context.Background(), []string{"probe", "--type", "readiness"}, &out, &errOut, deps)
	if code != ExitCodeSuccess {
		t.Fatalf("expected readiness probe success, got code=%d stderr=%q", code, errOut.String())
	}
	if strings.TrimSpace(out.String()) != "ok" {
		t.Fatalf("expected readiness probe output ok, got %q", out.String())
	}
}

func TestProbeReadinessFailsWhenControlBackendMissing(t *testing.T) {
	deps := newStatusDeps(t)
	deps.ControlBackend = nil
	var out bytes.Buffer
	var errOut bytes.Buffer

	code := Execute(context.Background(), []string{"probe", "--type", "readiness"}, &out, &errOut, deps)
	if code != ExitCodeUnavailable {
		t.Fatalf("expected readiness probe failure exit code %d, got %d stderr=%q", ExitCodeUnavailable, code, errOut.String())
	}
	if !strings.Contains(errOut.String(), "control-backend") {
		t.Fatalf("expected readiness failure reason to mention control-backend, got %q", errOut.String())
	}
}

func TestProbeLivenessAlwaysReturnsOK(t *testing.T) {
	var out bytes.Buffer
	var errOut bytes.Buffer

	code := Execute(context.Background(), []string{"probe", "--type", "liveness"}, &out, &errOut, Deps{})
	if code != ExitCodeSuccess {
		t.Fatalf("expected liveness success, got code=%d stderr=%q", code, errOut.String())
	}
	if strings.TrimSpace(out.String()) != "ok" {
		t.Fatalf("expected liveness output ok, got %q", out.String())
	}
}
