package cmd

import (
	"bytes"
	"context"
	"testing"

	"github.com/un/portal/apps/agent-cli/internal/credentials"
	"github.com/un/portal/apps/agent-cli/internal/enroll"
	runtimepkg "github.com/un/portal/apps/agent-cli/internal/runtime"
	controlbackend "github.com/un/portal/packages/control-backend"
	backendruntime "github.com/un/portal/packages/control-backend/runtime"
)

type fakeServerRunner struct {
	called bool
	nodeID string
}

func (r *fakeServerRunner) Run(_ context.Context, identity enroll.NodeIdentity) error {
	r.called = true
	r.nodeID = identity.NodeID
	return nil
}

type serverBackend struct{}

func (b *serverBackend) ValidateSession(_ context.Context, _ string) (controlbackend.Identity, error) {
	return controlbackend.Identity{Subject: "control", OrgID: "org-a", NodeID: "node-a"}, nil
}

func (b *serverBackend) ListActivePorts(_ context.Context, _ controlbackend.SubscriptionScope) ([]controlbackend.ActivePort, error) {
	return nil, nil
}

func (b *serverBackend) UpsertActivePort(_ context.Context, _ controlbackend.ActivePort) error {
	return nil
}

func (b *serverBackend) DeleteActivePort(_ context.Context, _ controlbackend.RouteKey, _ string) error {
	return nil
}

func (b *serverBackend) RenewLease(_ context.Context, renewal controlbackend.LeaseRenewal) (controlbackend.Lease, error) {
	return controlbackend.Lease{LeaseID: renewal.LeaseID, ExpiresAtMS: renewal.TTLSecond * 1000}, nil
}

func (b *serverBackend) RevokeLease(_ context.Context, _ string) error {
	return nil
}

func TestRunServerDryRun(t *testing.T) {
	store := credentials.NewMemoryStore()
	if err := enroll.SaveIdentity(context.Background(), store, enroll.NodeIdentity{NodeID: "node-a", OrgID: "org-a", NetworkID: "net-a"}); err != nil {
		t.Fatalf("seed identity: %v", err)
	}
	runner := &fakeServerRunner{}
	deps := Deps{
		CredentialStore: store,
		ServerRuntime:   runner,
		ControlBackend:  &serverBackend{},
		BackendConfig:   backendruntime.Config{Mode: backendruntime.ModeMock, Endpoint: "http://localhost:3210", ControlToken: "control-token"},
	}

	var out bytes.Buffer
	var errOut bytes.Buffer
	code := Execute(context.Background(), []string{"run-server", "--dry-run"}, &out, &errOut, deps)
	if code != 0 {
		t.Fatalf("expected success, got code=%d stderr=%q", code, errOut.String())
	}
	if runner.called {
		t.Fatalf("runner should not be called in dry-run mode")
	}
}

func TestRunServerStartsRuntime(t *testing.T) {
	store := credentials.NewMemoryStore()
	if err := enroll.SaveIdentity(context.Background(), store, enroll.NodeIdentity{NodeID: "node-b", OrgID: "org-b", NetworkID: "net-b"}); err != nil {
		t.Fatalf("seed identity: %v", err)
	}
	runner := &fakeServerRunner{}
	deps := Deps{
		CredentialStore: store,
		ServerRuntime:   runner,
		ControlBackend:  &serverBackend{},
		BackendConfig:   backendruntime.Config{Mode: backendruntime.ModeMock, Endpoint: "http://localhost:3210", ControlToken: "control-token"},
	}

	var out bytes.Buffer
	var errOut bytes.Buffer
	code := Execute(context.Background(), []string{"run-server"}, &out, &errOut, deps)
	if code != 0 {
		t.Fatalf("expected success, got code=%d stderr=%q", code, errOut.String())
	}
	if !runner.called || runner.nodeID != "node-b" {
		t.Fatalf("runner was not called with loaded identity: called=%v node=%s", runner.called, runner.nodeID)
	}
}

func TestConfigureServerDiscoveryWiresLoopWhenPortsConfigured(t *testing.T) {
	t.Setenv("AGENT_DISCOVERY_PORTS", "8080,8443")
	t.Setenv("AGENT_DISCOVERY_ALLOWLIST_PORTS", "8443")
	t.Setenv("AGENT_DISCOVERY_NODE_ALLOWLIST_PORTS", "8443")

	runtimeDeps := &runtimepkg.ServerRuntime{}
	err := configureServerDiscovery(runtimeDeps, Deps{ControlBackend: &serverBackend{}}, enroll.NodeIdentity{NodeID: "node-a", OrgID: "org-a", NetworkID: "net-a"})
	if err != nil {
		t.Fatalf("configure server discovery failed: %v", err)
	}
	if runtimeDeps.Discovery == nil {
		t.Fatalf("expected discovery loop to be configured")
	}
	if runtimeDeps.LeaseScheduler == nil {
		t.Fatalf("expected lease scheduler to be configured")
	}
}
