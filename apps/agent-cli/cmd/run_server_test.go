package cmd

import (
	"bytes"
	"context"
	"testing"

	"github.com/remcode/l4-tunnel/apps/agent-cli/internal/credentials"
	"github.com/remcode/l4-tunnel/apps/agent-cli/internal/enroll"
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

func TestRunServerDryRun(t *testing.T) {
	store := credentials.NewMemoryStore()
	if err := enroll.SaveIdentity(context.Background(), store, enroll.NodeIdentity{NodeID: "node-a", OrgID: "org-a", NetworkID: "net-a"}); err != nil {
		t.Fatalf("seed identity: %v", err)
	}
	runner := &fakeServerRunner{}
	deps := Deps{CredentialStore: store, ServerRuntime: runner}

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
	deps := Deps{CredentialStore: store, ServerRuntime: runner}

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
