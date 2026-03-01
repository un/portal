package auth

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	controlbackend "github.com/un/portal/packages/control-backend"
)

func TestLiveProviderStartAndExchange(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/v1/auth/login/start":
			_, _ = fmt.Fprint(w, `{"login_url":"https://issuer.example/auth","state":"state-1","expires_at":"2099-02-28T20:00:00Z"}`)
		case "/v1/auth/login/exchange":
			_, _ = fmt.Fprint(w, `{"access_token":"access-1","refresh_token":"refresh-1","expires_in_seconds":900}`)
		case "/v1/auth/session":
			if strings.TrimSpace(r.Header.Get("Authorization")) == "Bearer access-1" {
				_, _ = fmt.Fprint(w, `{"identity":{"org_id":"org-1","node_id":"node-1","subject":"user-1"}}`)
				return
			}
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = fmt.Fprint(w, `{"error":{"code":"AUTH_INVALID_TOKEN","message":"invalid token"}}`)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer server.Close()

	provider, err := NewLiveProvider(server.URL, LiveProviderOptions{})
	if err != nil {
		t.Fatalf("new live provider: %v", err)
	}

	start, err := provider.StartLogin(context.Background())
	if err != nil {
		t.Fatalf("start login: %v", err)
	}
	if start.State != "state-1" {
		t.Fatalf("unexpected start state: %q", start.State)
	}

	tokens, err := provider.ExchangeCode(context.Background(), start.State, "code-1")
	if err != nil {
		t.Fatalf("exchange code: %v", err)
	}
	if tokens.AccessToken != "access-1" || tokens.RefreshToken != "refresh-1" {
		t.Fatalf("unexpected token response: %#v", tokens)
	}

	identity, err := provider.ValidateSession(context.Background(), tokens.AccessToken)
	if err != nil {
		t.Fatalf("validate session: %v", err)
	}
	if identity.Subject != "user-1" {
		t.Fatalf("unexpected identity: %#v", identity)
	}
}

func TestLiveProviderExchangeRejectsInvalidState(t *testing.T) {
	provider, err := NewLiveProvider("https://example.test", LiveProviderOptions{Now: func() time.Time { return time.Date(2026, 2, 28, 20, 0, 0, 0, time.UTC) }})
	if err != nil {
		t.Fatalf("new live provider: %v", err)
	}

	_, exchangeErr := provider.ExchangeCode(context.Background(), "unknown", "code-1")
	if exchangeErr == nil {
		t.Fatalf("expected invalid state error")
	}
	var backendErr *controlbackend.BackendError
	if !strings.Contains(exchangeErr.Error(), "invalid login state") {
		t.Fatalf("expected invalid state error, got %v", exchangeErr)
	}
	if !errors.As(exchangeErr, &backendErr) {
		t.Fatalf("expected backend error type")
	}
}

func TestMockProviderRefresh(t *testing.T) {
	provider := NewMockProvider()
	start, err := provider.StartLogin(context.Background())
	if err != nil {
		t.Fatalf("start login: %v", err)
	}

	tokens, err := provider.ExchangeCode(context.Background(), start.State, "code")
	if err != nil {
		t.Fatalf("exchange code: %v", err)
	}

	refreshed, err := provider.Refresh(context.Background(), tokens.RefreshToken)
	if err != nil {
		t.Fatalf("refresh: %v", err)
	}
	if refreshed.AccessToken == "" || refreshed.RefreshToken == "" {
		t.Fatalf("expected refreshed tokens")
	}
}
