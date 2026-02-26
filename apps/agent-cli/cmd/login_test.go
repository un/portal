package cmd

import (
	"bytes"
	"context"
	"errors"
	"testing"

	"github.com/remcode/l4-tunnel/apps/agent-cli/internal/auth"
	"github.com/remcode/l4-tunnel/apps/agent-cli/internal/credentials"
	controlbackend "github.com/remcode/l4-tunnel/packages/control-backend"
)

type fakeAuthProvider struct {
	start       auth.StartResponse
	exchanged   auth.TokenResponse
	refreshed   auth.TokenResponse
	validateErr error
	refreshedID controlbackend.Identity
	validateN   int
}

func (f *fakeAuthProvider) StartLogin(_ context.Context) (auth.StartResponse, error) {
	return f.start, nil
}

func (f *fakeAuthProvider) ExchangeCode(_ context.Context, _, _ string) (auth.TokenResponse, error) {
	return f.exchanged, nil
}

func (f *fakeAuthProvider) Refresh(_ context.Context, _ string) (auth.TokenResponse, error) {
	return f.refreshed, nil
}

func (f *fakeAuthProvider) ValidateSession(_ context.Context, _ string) (controlbackend.Identity, error) {
	f.validateN++
	if f.validateN == 1 && f.validateErr != nil {
		return controlbackend.Identity{}, f.validateErr
	}
	return f.refreshedID, nil
}

func TestLoginCommandPersistsSession(t *testing.T) {
	store := credentials.NewMemoryStore()
	provider := &fakeAuthProvider{
		start:       auth.StartResponse{LoginURL: "https://login.test", State: "state-1"},
		exchanged:   auth.TokenResponse{AccessToken: "access-1", RefreshToken: "refresh-1"},
		refreshed:   auth.TokenResponse{AccessToken: "access-2", RefreshToken: "refresh-2"},
		refreshedID: controlbackend.Identity{OrgID: "org-a", Subject: "user-a", NodeID: "node-a"},
	}

	deps := Deps{CredentialStore: store, AuthProvider: provider}
	var out bytes.Buffer
	var errOut bytes.Buffer
	code := Execute(context.Background(), []string{"login", "--auth-code", "abc"}, &out, &errOut, deps)
	if code != 0 {
		t.Fatalf("expected success, got code=%d stderr=%q", code, errOut.String())
	}

	session, err := auth.LoadSession(context.Background(), store)
	if err != nil {
		t.Fatalf("load session failed: %v", err)
	}
	if session.AccessToken != "access-1" || session.RefreshToken != "refresh-1" {
		t.Fatalf("unexpected session tokens: %#v", session)
	}
}

func TestLoginCommandRefreshesExpiredToken(t *testing.T) {
	store := credentials.NewMemoryStore()
	provider := &fakeAuthProvider{
		start:       auth.StartResponse{LoginURL: "https://login.test", State: "state-1"},
		exchanged:   auth.TokenResponse{AccessToken: "expired-token", RefreshToken: "refresh-1"},
		refreshed:   auth.TokenResponse{AccessToken: "access-2", RefreshToken: "refresh-2"},
		validateErr: controlbackend.NewBackendError("auth.validate", controlbackend.ErrorAuthExpiredToken, "expired", nil),
		refreshedID: controlbackend.Identity{OrgID: "org-a", Subject: "user-a", NodeID: "node-a"},
	}

	deps := Deps{CredentialStore: store, AuthProvider: provider}
	var out bytes.Buffer
	var errOut bytes.Buffer
	code := Execute(context.Background(), []string{"login", "--auth-code", "abc"}, &out, &errOut, deps)
	if code != 0 {
		t.Fatalf("expected success, got code=%d stderr=%q", code, errOut.String())
	}

	session, err := auth.LoadSession(context.Background(), store)
	if err != nil {
		t.Fatalf("load session failed: %v", err)
	}
	if session.AccessToken != "access-2" || session.RefreshToken != "refresh-2" {
		t.Fatalf("expected refreshed session, got %#v", session)
	}
}

func TestLoginCommandRequiresAuthCode(t *testing.T) {
	deps := Deps{CredentialStore: credentials.NewMemoryStore(), AuthProvider: &fakeAuthProvider{}}
	var out bytes.Buffer
	var errOut bytes.Buffer
	code := Execute(context.Background(), []string{"login"}, &out, &errOut, deps)
	if code != 2 {
		t.Fatalf("expected usage exit code, got %d", code)
	}
}

func TestLoadSessionNotFound(t *testing.T) {
	_, err := auth.LoadSession(context.Background(), credentials.NewMemoryStore())
	if !errors.Is(err, credentials.ErrNotFound) {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}
}
