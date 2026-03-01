package cmd

import (
	"bytes"
	"context"
	"testing"

	"github.com/un/portal/apps/agent-cli/internal/auth"
	"github.com/un/portal/apps/agent-cli/internal/credentials"
	"github.com/un/portal/apps/agent-cli/internal/enroll"
	runtimepkg "github.com/un/portal/apps/agent-cli/internal/runtime"
	backendruntime "github.com/un/portal/packages/control-backend/runtime"
)

func TestRunClientMissingSessionReturnsAuthExitCode(t *testing.T) {
	deps := Deps{
		CredentialStore: credentials.NewMemoryStore(),
		ClientRuntime:   &runtimepkg.ClientRuntime{ControlPlane: &runtimepkg.StaticControlPlane{}, BindManager: &runtimepkg.NoopBindManager{}},
		AuthProvider:    &staticAuthProvider{},
		ControlBackend:  &statusBackend{},
		BackendConfig:   backendruntime.Config{Mode: backendruntime.ModeMock, Endpoint: "http://localhost:3210", ControlToken: "control-token"},
	}

	var out bytes.Buffer
	var errOut bytes.Buffer
	code := Execute(context.Background(), []string{"run-client", "--dry-run"}, &out, &errOut, deps)
	if code != ExitCodeAuth {
		t.Fatalf("expected auth exit code %d, got %d", ExitCodeAuth, code)
	}
}

func TestEnrollConflictReturnsConflictExitCode(t *testing.T) {
	store := credentials.NewMemoryStore()
	if err := enroll.SaveIdentity(context.Background(), store, enroll.NodeIdentity{NodeID: "existing", OrgID: "org-1", NetworkID: "net-1"}); err != nil {
		t.Fatalf("seed identity: %v", err)
	}

	deps := Deps{CredentialStore: store, EnrollProvider: enroll.NewMockProvider()}
	var out bytes.Buffer
	var errOut bytes.Buffer
	code := Execute(context.Background(), []string{"enroll", "--bootstrap-token", "mock-bootstrap"}, &out, &errOut, deps)
	if code != ExitCodeConflict {
		t.Fatalf("expected conflict exit code %d, got %d", ExitCodeConflict, code)
	}
}

func TestRunClientBackendPreflightFailureReturnsPreflightCode(t *testing.T) {
	store := credentials.NewMemoryStore()
	if err := auth.SaveSession(context.Background(), store, auth.Session{AccessToken: "access", RefreshToken: "refresh"}); err != nil {
		t.Fatalf("seed session: %v", err)
	}

	deps := Deps{
		CredentialStore: store,
		ClientRuntime:   &runtimepkg.ClientRuntime{ControlPlane: &runtimepkg.StaticControlPlane{}, BindManager: &runtimepkg.NoopBindManager{}},
		AuthProvider:    &staticAuthProvider{},
		BackendConfig:   backendruntime.Config{Mode: backendruntime.ModeMock, Endpoint: "http://localhost:3210", ControlToken: "control-token"},
	}

	var out bytes.Buffer
	var errOut bytes.Buffer
	code := Execute(context.Background(), []string{"run-client", "--dry-run"}, &out, &errOut, deps)
	if code != ExitCodePreflight {
		t.Fatalf("expected preflight exit code %d, got %d", ExitCodePreflight, code)
	}
}
