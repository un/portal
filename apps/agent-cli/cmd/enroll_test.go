package cmd

import (
	"bytes"
	"context"
	"testing"

	"github.com/un/portal/apps/agent-cli/internal/credentials"
	"github.com/un/portal/apps/agent-cli/internal/enroll"
)

type fakeEnrollProvider struct {
	identity enroll.NodeIdentity
	err      error
	used     bool
}

func (f *fakeEnrollProvider) ExchangeBootstrap(_ context.Context, _ string) (enroll.NodeIdentity, error) {
	if f.err != nil {
		return enroll.NodeIdentity{}, f.err
	}
	if f.used {
		return enroll.NodeIdentity{}, errUsage
	}
	f.used = true
	return f.identity, nil
}

func TestEnrollCommandPersistsIdentity(t *testing.T) {
	store := credentials.NewMemoryStore()
	provider := &fakeEnrollProvider{identity: enroll.NodeIdentity{NodeID: "node-1", OrgID: "org-1", NetworkID: "net-1"}}
	deps := Deps{CredentialStore: store, EnrollProvider: provider, AuthProvider: nil}

	var out bytes.Buffer
	var errOut bytes.Buffer
	code := Execute(context.Background(), []string{"enroll", "--bootstrap-token", "token-1"}, &out, &errOut, deps)
	if code != 0 {
		t.Fatalf("expected success, got code=%d stderr=%q", code, errOut.String())
	}

	identity, err := enroll.LoadIdentity(context.Background(), store)
	if err != nil {
		t.Fatalf("load identity failed: %v", err)
	}
	if identity.NodeID != "node-1" {
		t.Fatalf("unexpected identity: %#v", identity)
	}
}

func TestEnrollCommandRequiresBootstrapToken(t *testing.T) {
	deps := Deps{CredentialStore: credentials.NewMemoryStore(), EnrollProvider: &fakeEnrollProvider{}}
	var out bytes.Buffer
	var errOut bytes.Buffer
	code := Execute(context.Background(), []string{"enroll"}, &out, &errOut, deps)
	if code != 2 {
		t.Fatalf("expected usage error code, got %d", code)
	}
}

func TestEnrollCommandIdempotentWhenIdentityMatches(t *testing.T) {
	store := credentials.NewMemoryStore()
	if err := enroll.SaveIdentity(context.Background(), store, enroll.NodeIdentity{NodeID: "node-1", OrgID: "org-1", NetworkID: "net-1"}); err != nil {
		t.Fatalf("seed identity: %v", err)
	}
	provider := &fakeEnrollProvider{identity: enroll.NodeIdentity{NodeID: "node-1", OrgID: "org-1", NetworkID: "net-1"}}
	deps := Deps{CredentialStore: store, EnrollProvider: provider}

	var out bytes.Buffer
	var errOut bytes.Buffer
	code := Execute(context.Background(), []string{"enroll", "--bootstrap-token", "token-1"}, &out, &errOut, deps)
	if code != ExitCodeSuccess {
		t.Fatalf("expected success, got code=%d stderr=%q", code, errOut.String())
	}
	if !bytes.Contains(out.Bytes(), []byte("already enrolled")) {
		t.Fatalf("expected idempotent message, got %q", out.String())
	}
}

func TestEnrollCommandConflictingIdentityReturnsConflictCode(t *testing.T) {
	store := credentials.NewMemoryStore()
	if err := enroll.SaveIdentity(context.Background(), store, enroll.NodeIdentity{NodeID: "node-local", OrgID: "org-1", NetworkID: "net-1"}); err != nil {
		t.Fatalf("seed identity: %v", err)
	}
	provider := &fakeEnrollProvider{identity: enroll.NodeIdentity{NodeID: "node-remote", OrgID: "org-1", NetworkID: "net-1"}}
	deps := Deps{CredentialStore: store, EnrollProvider: provider}

	var out bytes.Buffer
	var errOut bytes.Buffer
	code := Execute(context.Background(), []string{"enroll", "--bootstrap-token", "token-1"}, &out, &errOut, deps)
	if code != ExitCodeConflict {
		t.Fatalf("expected conflict code %d, got %d stderr=%q", ExitCodeConflict, code, errOut.String())
	}
}

func TestDemoEnrollTokenSingleUse(t *testing.T) {
	provider := enroll.NewMockProvider()
	store := credentials.NewMemoryStore()
	deps := Deps{CredentialStore: store, EnrollProvider: provider, AuthProvider: nil}

	firstOut := bytes.Buffer{}
	firstErr := bytes.Buffer{}
	firstCode := Execute(context.Background(), []string{"enroll", "--bootstrap-token", "mock-bootstrap"}, &firstOut, &firstErr, deps)
	if firstCode != 0 {
		t.Fatalf("first enroll should succeed: code=%d stderr=%q", firstCode, firstErr.String())
	}

	secondOut := bytes.Buffer{}
	secondErr := bytes.Buffer{}
	secondCode := Execute(context.Background(), []string{"enroll", "--bootstrap-token", "mock-bootstrap"}, &secondOut, &secondErr, deps)
	if secondCode == 0 {
		t.Fatalf("second enroll should fail for one-time token")
	}
}
