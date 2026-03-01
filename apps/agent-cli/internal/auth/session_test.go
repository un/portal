package auth

import (
	"context"
	"testing"
	"time"

	"github.com/un/portal/apps/agent-cli/internal/credentials"
	controlbackend "github.com/un/portal/packages/control-backend"
)

type refreshProvider struct {
	refreshed TokenResponse
	identity  controlbackend.Identity
	refreshN  int
}

func (p *refreshProvider) StartLogin(_ context.Context) (StartResponse, error) {
	return StartResponse{}, nil
}

func (p *refreshProvider) ExchangeCode(_ context.Context, _, _ string) (TokenResponse, error) {
	return TokenResponse{}, nil
}

func (p *refreshProvider) Refresh(_ context.Context, _ string) (TokenResponse, error) {
	p.refreshN++
	return p.refreshed, nil
}

func (p *refreshProvider) ValidateSession(_ context.Context, _ string) (controlbackend.Identity, error) {
	return p.identity, nil
}

func TestLoadSessionMigratesLegacyTokenKey(t *testing.T) {
	store := credentials.NewMemoryStore()
	if err := store.Save(context.Background(), legacySessionTokenKey, "legacy-token"); err != nil {
		t.Fatalf("seed legacy token: %v", err)
	}

	session, err := LoadSession(context.Background(), store)
	if err != nil {
		t.Fatalf("load session: %v", err)
	}
	if session.AccessToken != "legacy-token" || session.RefreshToken != "legacy-token" {
		t.Fatalf("unexpected migrated session: %#v", session)
	}
}

func TestEnsureRefreshedSessionRefreshesBeforeExpiry(t *testing.T) {
	store := credentials.NewMemoryStore()
	now := time.Now().UTC()
	if err := SaveSession(context.Background(), store, Session{
		AccessToken:      "access-old",
		RefreshToken:     "refresh-old",
		Identity:         controlbackend.Identity{OrgID: "org-a", Subject: "user-a", NodeID: "node-a"},
		IssuedAt:         now,
		AccessExpiresAt:  now.Add(30 * time.Second),
		RefreshExpiresAt: now.Add(24 * time.Hour),
	}); err != nil {
		t.Fatalf("seed session: %v", err)
	}

	provider := &refreshProvider{
		refreshed: TokenResponse{
			AccessToken:      "access-new",
			RefreshToken:     "refresh-new",
			IssuedAt:         now.Add(1 * time.Minute),
			AccessExpiresAt:  now.Add(16 * time.Minute),
			RefreshExpiresAt: now.Add(48 * time.Hour),
		},
		identity: controlbackend.Identity{OrgID: "org-a", Subject: "user-a", NodeID: "node-a"},
	}

	loaded, err := LoadSession(context.Background(), store)
	if err != nil {
		t.Fatalf("load session: %v", err)
	}

	updated, refreshed, err := EnsureRefreshedSession(context.Background(), provider, store, loaded, now, 120*time.Second)
	if err != nil {
		t.Fatalf("ensure refreshed session: %v", err)
	}
	if !refreshed {
		t.Fatalf("expected refresh to run")
	}
	if updated.AccessToken != "access-new" || updated.RefreshToken != "refresh-new" {
		t.Fatalf("unexpected refreshed session: %#v", updated)
	}
	if provider.refreshN != 1 {
		t.Fatalf("expected one refresh call, got %d", provider.refreshN)
	}
}

func TestEnsureRefreshedSessionSkipsWhenNotNearExpiry(t *testing.T) {
	store := credentials.NewMemoryStore()
	now := time.Now().UTC()
	seed := Session{
		AccessToken:      "access-old",
		RefreshToken:     "refresh-old",
		Identity:         controlbackend.Identity{OrgID: "org-a", Subject: "user-a", NodeID: "node-a"},
		IssuedAt:         now,
		AccessExpiresAt:  now.Add(10 * time.Minute),
		RefreshExpiresAt: now.Add(24 * time.Hour),
	}
	if err := SaveSession(context.Background(), store, seed); err != nil {
		t.Fatalf("seed session: %v", err)
	}

	provider := &refreshProvider{}
	updated, refreshed, err := EnsureRefreshedSession(context.Background(), provider, store, seed, now, 120*time.Second)
	if err != nil {
		t.Fatalf("ensure refreshed session: %v", err)
	}
	if refreshed {
		t.Fatalf("expected refresh to be skipped")
	}
	if updated.AccessToken != seed.AccessToken {
		t.Fatalf("expected unchanged session")
	}
	if provider.refreshN != 0 {
		t.Fatalf("expected no refresh calls, got %d", provider.refreshN)
	}
}
