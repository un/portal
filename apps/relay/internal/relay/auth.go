package relay

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"strings"
	"time"

	controlbackend "github.com/remcode/l4-tunnel/packages/control-backend"
)

var (
	ErrAuthTokenRequired   = errors.New("auth token is required")
	ErrTenantScopeMismatch = errors.New("tenant scope mismatch")
	ErrNodeScopeMismatch   = errors.New("node scope mismatch")
)

type AuthRequest struct {
	Token           string
	RequestedOrgID  string
	RequestedNodeID string
}

type AuthSession struct {
	SessionID       string
	Identity        controlbackend.Identity
	TenantID        string
	AuthenticatedAt time.Time
}

type AuthHandshake struct {
	validator controlbackend.AuthValidator
	now       func() time.Time
	random    io.Reader
}

func NewAuthHandshake(validator controlbackend.AuthValidator) *AuthHandshake {
	return &AuthHandshake{
		validator: validator,
		now:       time.Now,
		random:    rand.Reader,
	}
}

func (a *AuthHandshake) Authenticate(ctx context.Context, request AuthRequest) (AuthSession, error) {
	token := strings.TrimSpace(request.Token)
	if token == "" {
		return AuthSession{}, ErrAuthTokenRequired
	}

	identity, err := a.validator.ValidateSession(ctx, token)
	if err != nil {
		return AuthSession{}, fmt.Errorf("validate session: %w", err)
	}

	if request.RequestedOrgID != "" && !strings.EqualFold(strings.TrimSpace(request.RequestedOrgID), identity.OrgID) {
		return AuthSession{}, ErrTenantScopeMismatch
	}
	if request.RequestedNodeID != "" && !strings.EqualFold(strings.TrimSpace(request.RequestedNodeID), identity.NodeID) {
		return AuthSession{}, ErrNodeScopeMismatch
	}

	sessionID, err := randomSessionID(a.random)
	if err != nil {
		return AuthSession{}, fmt.Errorf("generate session id: %w", err)
	}

	return AuthSession{
		SessionID:       sessionID,
		Identity:        identity,
		TenantID:        identity.OrgID,
		AuthenticatedAt: a.now().UTC(),
	}, nil
}

func randomSessionID(reader io.Reader) (string, error) {
	buf := make([]byte, 16)
	if _, err := io.ReadFull(reader, buf); err != nil {
		return "", err
	}
	return hex.EncodeToString(buf), nil
}
