package auth

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/un/portal/apps/agent-cli/internal/credentials"
	controlbackend "github.com/un/portal/packages/control-backend"
)

const (
	SessionStoreKey        = "agent/session"
	legacySessionTokenKey  = "agent/session-token"
	legacySessionJSONKey   = "agent/session-demo"
	legacySessionEnv       = "AGENT_SESSION_TOKEN"
	defaultRefreshLeadTime = 120 * time.Second
)

type Session struct {
	AccessToken      string                  `json:"access_token"`
	RefreshToken     string                  `json:"refresh_token"`
	Identity         controlbackend.Identity `json:"identity"`
	IssuedAt         time.Time               `json:"issued_at"`
	AccessExpiresAt  time.Time               `json:"access_expires_at"`
	RefreshExpiresAt time.Time               `json:"refresh_expires_at"`
}

func (s Session) Validate() error {
	if strings.TrimSpace(s.AccessToken) == "" || strings.TrimSpace(s.RefreshToken) == "" {
		return fmt.Errorf("both access and refresh token are required")
	}
	return nil
}

func (s Session) ShouldRefresh(now time.Time, threshold time.Duration) bool {
	if threshold <= 0 {
		threshold = defaultRefreshLeadTime
	}
	if s.AccessExpiresAt.IsZero() {
		return false
	}
	return !s.AccessExpiresAt.After(now.Add(threshold))
}

func SaveSession(ctx context.Context, store credentials.Store, session Session) error {
	if store == nil {
		return fmt.Errorf("credentials store is not configured")
	}
	if err := session.Validate(); err != nil {
		return err
	}

	payload, err := json.Marshal(session)
	if err != nil {
		return fmt.Errorf("marshal session: %w", err)
	}

	if err := store.Save(ctx, SessionStoreKey, string(payload)); err != nil {
		return fmt.Errorf("store session: %w", err)
	}

	return nil
}

func LoadSession(ctx context.Context, store credentials.Store) (Session, error) {
	if store == nil {
		return Session{}, fmt.Errorf("credentials store is not configured")
	}

	payload, err := store.Load(ctx, SessionStoreKey)
	if err != nil {
		if !errors.Is(err, credentials.ErrNotFound) {
			return Session{}, fmt.Errorf("load session: %w", err)
		}

		migrated, migrateErr := migrateLegacySession(ctx, store)
		if migrateErr != nil {
			return Session{}, migrateErr
		}
		return migrated, nil
	}

	session, err := decodeSession(payload)
	if err != nil {
		return Session{}, err
	}
	return session, nil
}

func EnsureRefreshedSession(ctx context.Context, provider Provider, store credentials.Store, session Session, now time.Time, threshold time.Duration) (Session, bool, error) {
	if provider == nil {
		return Session{}, false, fmt.Errorf("auth provider is not configured")
	}
	if store == nil {
		return Session{}, false, fmt.Errorf("credentials store is not configured")
	}

	if !session.ShouldRefresh(now, threshold) {
		return session, false, nil
	}

	tokens, err := provider.Refresh(ctx, session.RefreshToken)
	if err != nil {
		if isRevokedSessionError(err) {
			_ = store.Delete(ctx, SessionStoreKey)
		}
		return Session{}, false, fmt.Errorf("refresh session: %w", err)
	}

	identity, err := provider.ValidateSession(ctx, tokens.AccessToken)
	if err != nil {
		if isRevokedSessionError(err) {
			_ = store.Delete(ctx, SessionStoreKey)
		}
		return Session{}, false, fmt.Errorf("validate refreshed session: %w", err)
	}

	updated := Session{
		AccessToken:      tokens.AccessToken,
		RefreshToken:     tokens.RefreshToken,
		Identity:         identity,
		IssuedAt:         tokens.IssuedAt,
		AccessExpiresAt:  tokens.AccessExpiresAt,
		RefreshExpiresAt: tokens.RefreshExpiresAt,
	}
	if updated.IssuedAt.IsZero() {
		updated.IssuedAt = now.UTC()
	}
	if err := SaveSession(ctx, store, updated); err != nil {
		return Session{}, false, err
	}

	return updated, true, nil
}

func isRevokedSessionError(err error) bool {
	var backendErr *controlbackend.BackendError
	if !errors.As(err, &backendErr) {
		return false
	}
	return backendErr.Code == controlbackend.ErrorAuthInvalidToken || backendErr.Code == controlbackend.ErrorAuthExpiredToken
}

func migrateLegacySession(ctx context.Context, store credentials.Store) (Session, error) {
	legacyPayload, payloadErr := store.Load(ctx, legacySessionJSONKey)
	if payloadErr == nil {
		session, err := decodeLegacySession(legacyPayload)
		if err != nil {
			return Session{}, fmt.Errorf("migrate legacy session payload: %w", err)
		}
		if err := SaveSession(ctx, store, session); err != nil {
			return Session{}, fmt.Errorf("migrate legacy session payload: %w", err)
		}
		_ = store.Delete(ctx, legacySessionJSONKey)
		return session, nil
	}
	if payloadErr != nil && !errors.Is(payloadErr, credentials.ErrNotFound) {
		return Session{}, fmt.Errorf("load legacy session payload: %w", payloadErr)
	}

	legacyToken, tokenErr := store.Load(ctx, legacySessionTokenKey)
	if tokenErr != nil && !errors.Is(tokenErr, credentials.ErrNotFound) {
		return Session{}, fmt.Errorf("load legacy session token: %w", tokenErr)
	}
	if tokenErr == nil {
		session := sessionFromLegacyToken(legacyToken, time.Now().UTC())
		if err := SaveSession(ctx, store, session); err != nil {
			return Session{}, fmt.Errorf("migrate legacy session token: %w", err)
		}
		_ = store.Delete(ctx, legacySessionTokenKey)
		return session, nil
	}

	if envToken := strings.TrimSpace(os.Getenv(legacySessionEnv)); envToken != "" {
		session := sessionFromLegacyToken(envToken, time.Now().UTC())
		if err := SaveSession(ctx, store, session); err != nil {
			return Session{}, fmt.Errorf("migrate %s: %w", legacySessionEnv, err)
		}
		return session, nil
	}

	return Session{}, credentials.ErrNotFound
}

func decodeSession(payload string) (Session, error) {
	var session Session
	if err := json.Unmarshal([]byte(payload), &session); err != nil {
		return Session{}, fmt.Errorf("unmarshal session: %w", err)
	}
	if err := session.Validate(); err != nil {
		return Session{}, fmt.Errorf("invalid session: %w", err)
	}
	return session, nil
}

func decodeLegacySession(payload string) (Session, error) {
	var legacy struct {
		AccessToken  string `json:"access_token"`
		RefreshToken string `json:"refresh_token"`
		Subject      string `json:"subject"`
		OrgID        string `json:"org_id"`
		NodeID       string `json:"node_id"`
	}
	if err := json.Unmarshal([]byte(payload), &legacy); err != nil {
		return Session{}, fmt.Errorf("unmarshal legacy payload: %w", err)
	}

	now := time.Now().UTC()
	session := Session{
		AccessToken:      strings.TrimSpace(legacy.AccessToken),
		RefreshToken:     strings.TrimSpace(legacy.RefreshToken),
		Identity:         controlbackend.Identity{Subject: strings.TrimSpace(legacy.Subject), OrgID: strings.TrimSpace(legacy.OrgID), NodeID: strings.TrimSpace(legacy.NodeID)},
		IssuedAt:         now,
		AccessExpiresAt:  now.Add(15 * time.Minute),
		RefreshExpiresAt: now.Add(24 * time.Hour),
	}
	if session.RefreshToken == "" {
		session.RefreshToken = session.AccessToken
	}
	if err := session.Validate(); err != nil {
		return Session{}, err
	}
	return session, nil
}

func sessionFromLegacyToken(token string, now time.Time) Session {
	token = strings.TrimSpace(token)
	return Session{
		AccessToken:      token,
		RefreshToken:     token,
		IssuedAt:         now,
		AccessExpiresAt:  now.Add(15 * time.Minute),
		RefreshExpiresAt: now.Add(24 * time.Hour),
	}
}
