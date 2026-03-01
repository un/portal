package cmd

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"github.com/un/portal/apps/agent-cli/internal/auth"
	"github.com/un/portal/apps/agent-cli/internal/credentials"
	"github.com/un/portal/apps/agent-cli/internal/enroll"
	runtimepkg "github.com/un/portal/apps/agent-cli/internal/runtime"
	controlbackend "github.com/un/portal/packages/control-backend"
	backendruntime "github.com/un/portal/packages/control-backend/runtime"
)

type permissiveAuthProvider struct{}

func (p *permissiveAuthProvider) StartLogin(_ context.Context) (auth.StartResponse, error) {
	return auth.StartResponse{LoginURL: "https://login.test", State: "state-test"}, nil
}

func (p *permissiveAuthProvider) ExchangeCode(_ context.Context, _, _ string) (auth.TokenResponse, error) {
	return auth.TokenResponse{AccessToken: "access", RefreshToken: "refresh"}, nil
}

func (p *permissiveAuthProvider) Refresh(_ context.Context, _ string) (auth.TokenResponse, error) {
	return auth.TokenResponse{AccessToken: "access", RefreshToken: "refresh"}, nil
}

func (p *permissiveAuthProvider) ValidateSession(_ context.Context, token string) (controlbackend.Identity, error) {
	if strings.TrimSpace(token) == "" {
		return controlbackend.Identity{}, controlbackend.NewBackendError("auth.validate", controlbackend.ErrorAuthInvalidToken, "missing token", nil)
	}
	return controlbackend.Identity{OrgID: "org-test", Subject: "subject-test", NodeID: "node-test"}, nil
}

type healthyBackend struct{}

func (b *healthyBackend) ValidateSession(_ context.Context, token string) (controlbackend.Identity, error) {
	if strings.TrimSpace(token) == "" {
		return controlbackend.Identity{}, controlbackend.NewBackendError("controlbackend.health", controlbackend.ErrorAuthInvalidToken, "missing token", nil)
	}
	return controlbackend.Identity{OrgID: "org-test", Subject: "control-subject", NodeID: "control-node"}, nil
}

func (b *healthyBackend) ListActivePorts(_ context.Context, _ controlbackend.SubscriptionScope) ([]controlbackend.ActivePort, error) {
	return []controlbackend.ActivePort{{Key: controlbackend.RouteKey{OrgID: "org-test", NetworkID: "net-test", ServerNodeID: "node-test", RemotePort: 8080}, Advertiser: "node-test", LeaseID: "lease-1"}}, nil
}

func (b *healthyBackend) UpsertActivePort(_ context.Context, _ controlbackend.ActivePort) error {
	return nil
}

func (b *healthyBackend) DeleteActivePort(_ context.Context, _ controlbackend.RouteKey, _ string) error {
	return nil
}

func testDeps(t *testing.T) Deps {
	t.Helper()
	store := credentials.NewMemoryStore()
	if err := auth.SaveSession(context.Background(), store, auth.Session{AccessToken: "access", RefreshToken: "refresh", Identity: controlbackend.Identity{OrgID: "org-test", Subject: "subject-test", NodeID: "node-test"}}); err != nil {
		t.Fatalf("seed session: %v", err)
	}
	if err := enroll.SaveIdentity(context.Background(), store, enroll.NodeIdentity{NodeID: "node-server-mock", OrgID: "org-mock", NetworkID: "net-mock"}); err != nil {
		t.Fatalf("seed identity: %v", err)
	}
	return Deps{
		CredentialStore: store,
		AuthProvider:    &permissiveAuthProvider{},
		EnrollProvider:  enroll.NewMockProvider(),
		ServerRuntime: &runtimepkg.ServerRuntime{
			Registry:          runtimepkg.NewMemoryServerSessionRegistry(),
			Source:            &runtimepkg.BlockingStreamSource{},
			Handler:           &runtimepkg.DiscardStreamHandler{},
			HeartbeatInterval: 5,
		},
		ClientRuntime: &runtimepkg.ClientRuntime{
			ControlPlane: &runtimepkg.StaticControlPlane{},
			BindManager:  &runtimepkg.NoopBindManager{},
			SyncInterval: 5,
		},
		ControlBackend: &healthyBackend{},
		BackendConfig:  backendruntime.Config{Mode: backendruntime.ModeMock, Endpoint: "http://localhost:3210", ControlToken: "control-token"},
		AgentMode:      "client",
	}
}

func TestExecutePrintsHelpWithNoArgs(t *testing.T) {
	var out bytes.Buffer
	var errOut bytes.Buffer

	code := Execute(context.Background(), nil, &out, &errOut, testDeps(t))
	if code != 0 {
		t.Fatalf("expected exit 0, got %d", code)
	}

	text := out.String()
	for _, cmd := range []string{"login", "enroll", "run-client", "run-server", "status", "diagnostics"} {
		if !strings.Contains(text, cmd) {
			t.Fatalf("expected help to include %q, got %q", cmd, text)
		}
	}
}

func TestExecuteKnownCommandsParse(t *testing.T) {
	commands := [][]string{
		{"login", "--auth-code", "mock-code"},
		{"enroll", "--bootstrap-token", "mock-bootstrap"},
		{"run-client", "--dry-run"},
		{"run-server", "--dry-run"},
		{"status"},
		{"diagnostics"},
	}

	for _, command := range commands {
		t.Run(command[0], func(t *testing.T) {
			var out bytes.Buffer
			var errOut bytes.Buffer
			code := Execute(context.Background(), command, &out, &errOut, testDeps(t))
			if code != 0 {
				t.Fatalf("expected exit 0, got %d with stderr=%q", code, errOut.String())
			}
		})
	}
}

func TestExecuteUnknownCommand(t *testing.T) {
	var out bytes.Buffer
	var errOut bytes.Buffer

	code := Execute(context.Background(), []string{"wat"}, &out, &errOut, testDeps(t))
	if code != 2 {
		t.Fatalf("expected exit 2, got %d", code)
	}
	if !strings.Contains(errOut.String(), "unknown command") {
		t.Fatalf("expected unknown command error, got %q", errOut.String())
	}
}

func TestDefaultDepsUsesBackendControlPlaneByDefault(t *testing.T) {
	t.Setenv("CONTROL_BACKEND_MODE", "mock")
	t.Setenv("CONTROL_BACKEND_ENDPOINT", "http://localhost:3210")
	t.Setenv("CONTROL_BACKEND_TOKEN", "mock-control-token")

	deps := DefaultDeps()
	clientRuntime, ok := deps.ClientRuntime.(*runtimepkg.ClientRuntime)
	if !ok {
		t.Fatalf("expected default client runtime type, got %T", deps.ClientRuntime)
	}
	if _, ok := clientRuntime.ControlPlane.(*runtimepkg.BackendControlPlane); !ok {
		t.Fatalf("expected backend control plane, got %T", clientRuntime.ControlPlane)
	}
}

func TestDefaultDepsAppliesBindPolicyConfig(t *testing.T) {
	t.Setenv("CONTROL_BACKEND_MODE", "mock")
	t.Setenv("CONTROL_BACKEND_ENDPOINT", "http://localhost:3210")
	t.Setenv("AGENT_BIND_CONFLICT_POLICY", "remap")
	t.Setenv("AGENT_BIND_REMAP_START", "4100")
	t.Setenv("AGENT_BIND_REMAP_FINISH", "4200")

	deps := DefaultDeps()
	clientRuntime, ok := deps.ClientRuntime.(*runtimepkg.ClientRuntime)
	if !ok {
		t.Fatalf("expected default client runtime type, got %T", deps.ClientRuntime)
	}
	binds, ok := clientRuntime.BindManager.(*runtimepkg.LocalBindManager)
	if !ok {
		t.Fatalf("expected local bind manager, got %T", clientRuntime.BindManager)
	}
	if binds.ConflictPolicy != runtimepkg.PortConflictPolicyRemap {
		t.Fatalf("expected remap conflict policy, got %s", binds.ConflictPolicy)
	}
	if binds.RemapRangeStart != 4100 || binds.RemapRangeFinish != 4200 {
		t.Fatalf("unexpected remap range: %d-%d", binds.RemapRangeStart, binds.RemapRangeFinish)
	}
}

func TestDefaultDepsBindPolicyConfigErrorSetsInitError(t *testing.T) {
	t.Setenv("CONTROL_BACKEND_MODE", "mock")
	t.Setenv("CONTROL_BACKEND_ENDPOINT", "http://localhost:3210")
	t.Setenv("AGENT_BIND_CONFLICT_POLICY", "unknown")

	deps := DefaultDeps()
	if deps.InitError == nil {
		t.Fatalf("expected init error when bind policy config is invalid")
	}
}
