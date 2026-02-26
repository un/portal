package auth

import (
	"context"
	"fmt"

	controlbackend "github.com/remcode/l4-tunnel/packages/control-backend"
)

type StartResponse struct {
	LoginURL string
	State    string
}

type TokenResponse struct {
	AccessToken  string
	RefreshToken string
}

type Provider interface {
	StartLogin(ctx context.Context) (StartResponse, error)
	ExchangeCode(ctx context.Context, state, authCode string) (TokenResponse, error)
	Refresh(ctx context.Context, refreshToken string) (TokenResponse, error)
	ValidateSession(ctx context.Context, accessToken string) (controlbackend.Identity, error)
}

type DemoProvider struct{}

func NewDemoProvider() *DemoProvider {
	return &DemoProvider{}
}

func (p *DemoProvider) StartLogin(_ context.Context) (StartResponse, error) {
	return StartResponse{
		LoginURL: "https://example.invalid/login?state=demo-state",
		State:    "demo-state",
	}, nil
}

func (p *DemoProvider) ExchangeCode(_ context.Context, state, authCode string) (TokenResponse, error) {
	if state != "demo-state" {
		return TokenResponse{}, controlbackend.NewBackendError("auth.exchange", controlbackend.ErrorAuthInvalidToken, "invalid login state", nil)
	}
	if authCode != "demo-code" {
		return TokenResponse{}, controlbackend.NewBackendError("auth.exchange", controlbackend.ErrorAuthInvalidToken, "invalid auth code", nil)
	}

	return TokenResponse{AccessToken: "demo-access", RefreshToken: "demo-refresh"}, nil
}

func (p *DemoProvider) Refresh(_ context.Context, refreshToken string) (TokenResponse, error) {
	if refreshToken != "demo-refresh" {
		return TokenResponse{}, controlbackend.NewBackendError("auth.refresh", controlbackend.ErrorAuthInvalidToken, "invalid refresh token", nil)
	}

	return TokenResponse{AccessToken: "demo-access", RefreshToken: "demo-refresh"}, nil
}

func (p *DemoProvider) ValidateSession(_ context.Context, accessToken string) (controlbackend.Identity, error) {
	switch accessToken {
	case "demo-access":
		return controlbackend.Identity{OrgID: "org-demo", NodeID: "node-demo", Subject: "user-demo"}, nil
	case "demo-expired":
		return controlbackend.Identity{}, controlbackend.NewBackendError("auth.validate", controlbackend.ErrorAuthExpiredToken, "access token expired", nil)
	default:
		return controlbackend.Identity{}, controlbackend.NewBackendError("auth.validate", controlbackend.ErrorAuthInvalidToken, fmt.Sprintf("invalid access token %q", accessToken), nil)
	}
}
