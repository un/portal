package cmd

import (
	"bytes"
	"context"
	"testing"

	"github.com/un/portal/apps/agent-cli/internal/auth"
	"github.com/un/portal/apps/agent-cli/internal/credentials"
	"github.com/un/portal/apps/agent-cli/internal/enroll"
	controlbackend "github.com/un/portal/packages/control-backend"
	backendruntime "github.com/un/portal/packages/control-backend/runtime"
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

type staticAuthProvider struct{}

func (p *staticAuthProvider) StartLogin(_ context.Context) (auth.StartResponse, error) {
	return auth.StartResponse{LoginURL: "https://login.test", State: "state"}, nil
}

func (p *staticAuthProvider) ExchangeCode(_ context.Context, _, _ string) (auth.TokenResponse, error) {
	return auth.TokenResponse{AccessToken: "access", RefreshToken: "refresh"}, nil
}

func (p *staticAuthProvider) Refresh(_ context.Context, _ string) (auth.TokenResponse, error) {
	return auth.TokenResponse{AccessToken: "access", RefreshToken: "refresh"}, nil
}

func (p *staticAuthProvider) ValidateSession(_ context.Context, _ string) (controlbackend.Identity, error) {
	return controlbackend.Identity{Subject: "subject-b", OrgID: "org-b", NodeID: "node-b"}, nil
}

type staticBackend struct{}

func (b *staticBackend) ValidateSession(_ context.Context, _ string) (controlbackend.Identity, error) {
	return controlbackend.Identity{Subject: "control", OrgID: "org-b", NodeID: "node-b"}, nil
}

func (b *staticBackend) ListActivePorts(_ context.Context, _ controlbackend.SubscriptionScope) ([]controlbackend.ActivePort, error) {
	return nil, nil
}

func (b *staticBackend) UpsertActivePort(_ context.Context, _ controlbackend.ActivePort) error {
	return nil
}

func (b *staticBackend) DeleteActivePort(_ context.Context, _ controlbackend.RouteKey, _ string) error {
	return nil
}

func TestRunClientDryRun(t *testing.T) {
	store := credentials.NewMemoryStore()
	if err := auth.SaveSession(context.Background(), store, auth.Session{AccessToken: "access", RefreshToken: "refresh", Identity: controlbackend.Identity{Subject: "subject-a", OrgID: "org-a", NodeID: "node-a"}}); err != nil {
		t.Fatalf("seed session: %v", err)
	}
	if err := enroll.SaveIdentity(context.Background(), store, enroll.NodeIdentity{NodeID: "node-a", OrgID: "org-a", NetworkID: "net-a"}); err != nil {
		t.Fatalf("seed identity: %v", err)
	}
	runner := &fakeClientRunner{}
	deps := Deps{
		CredentialStore: store,
		ClientRuntime:   runner,
		AuthProvider:    &staticAuthProvider{},
		ControlBackend:  &staticBackend{},
		BackendConfig:   backendruntime.Config{Mode: backendruntime.ModeMock, Endpoint: "http://localhost:3210", ControlToken: "control-token"},
	}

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
	if err := auth.SaveSession(context.Background(), store, auth.Session{AccessToken: "access", RefreshToken: "refresh", Identity: controlbackend.Identity{Subject: "subject-b", OrgID: "org-b", NodeID: "node-b"}}); err != nil {
		t.Fatalf("seed session: %v", err)
	}
	if err := enroll.SaveIdentity(context.Background(), store, enroll.NodeIdentity{NodeID: "node-b", OrgID: "org-b", NetworkID: "net-b"}); err != nil {
		t.Fatalf("seed identity: %v", err)
	}
	runner := &fakeClientRunner{}
	deps := Deps{
		CredentialStore: store,
		ClientRuntime:   runner,
		AuthProvider:    &staticAuthProvider{},
		ControlBackend:  &staticBackend{},
		BackendConfig:   backendruntime.Config{Mode: backendruntime.ModeMock, Endpoint: "http://localhost:3210", ControlToken: "control-token"},
	}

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

func TestRunClientFailsWhenEnrollmentIdentityMissing(t *testing.T) {
	store := credentials.NewMemoryStore()
	if err := auth.SaveSession(context.Background(), store, auth.Session{AccessToken: "access", RefreshToken: "refresh", Identity: controlbackend.Identity{Subject: "subject-c", OrgID: "org-c", NodeID: "node-c"}}); err != nil {
		t.Fatalf("seed session: %v", err)
	}

	deps := Deps{
		CredentialStore: store,
		ClientRuntime:   &fakeClientRunner{},
		AuthProvider:    &staticAuthProvider{},
		ControlBackend:  &staticBackend{},
		BackendConfig:   backendruntime.Config{Mode: backendruntime.ModeMock, Endpoint: "http://localhost:3210", ControlToken: "control-token"},
	}

	var out bytes.Buffer
	var errOut bytes.Buffer
	code := Execute(context.Background(), []string{"run-client", "--dry-run"}, &out, &errOut, deps)
	if code != ExitCodePreflight {
		t.Fatalf("expected preflight failure, got code=%d stderr=%q", code, errOut.String())
	}
}
