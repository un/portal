package cmd

import (
	"bytes"
	"context"
	"testing"

	"github.com/remcode/l4-tunnel/apps/agent-cli/internal/auth"
	"github.com/remcode/l4-tunnel/apps/agent-cli/internal/credentials"
	controlbackend "github.com/remcode/l4-tunnel/packages/control-backend"
)

type fakeClientRunner struct {
	called  bool
	subject string
}

func (r *fakeClientRunner) Run(_ context.Context, session auth.Session) error {
	r.called = true
	r.subject = session.Identity.Subject
	return nil
}

func TestRunClientDryRun(t *testing.T) {
	store := credentials.NewMemoryStore()
	if err := auth.SaveSession(context.Background(), store, auth.Session{AccessToken: "access", RefreshToken: "refresh", Identity: controlbackend.Identity{Subject: "subject-a"}}); err != nil {
		t.Fatalf("seed session: %v", err)
	}
	runner := &fakeClientRunner{}
	deps := Deps{CredentialStore: store, ClientRuntime: runner}

	var out bytes.Buffer
	var errOut bytes.Buffer
	code := Execute(context.Background(), []string{"run-client", "--dry-run"}, &out, &errOut, deps)
	if code != 0 {
		t.Fatalf("expected success, got code=%d stderr=%q", code, errOut.String())
	}
	if runner.called {
		t.Fatalf("runner should not be called in dry-run")
	}
}

func TestRunClientStartsRuntime(t *testing.T) {
	store := credentials.NewMemoryStore()
	if err := auth.SaveSession(context.Background(), store, auth.Session{AccessToken: "access", RefreshToken: "refresh", Identity: controlbackend.Identity{Subject: "subject-b"}}); err != nil {
		t.Fatalf("seed session: %v", err)
	}
	runner := &fakeClientRunner{}
	deps := Deps{CredentialStore: store, ClientRuntime: runner}

	var out bytes.Buffer
	var errOut bytes.Buffer
	code := Execute(context.Background(), []string{"run-client"}, &out, &errOut, deps)
	if code != 0 {
		t.Fatalf("expected success, got code=%d stderr=%q", code, errOut.String())
	}
	if !runner.called || runner.subject != "subject-b" {
		t.Fatalf("runner not invoked with session subject: called=%v subject=%q", runner.called, runner.subject)
	}
}
