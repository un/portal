package auth

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/remcode/l4-tunnel/apps/agent-cli/internal/credentials"
	controlbackend "github.com/remcode/l4-tunnel/packages/control-backend"
)

const SessionStoreKey = "agent/session"

type Session struct {
	AccessToken  string                  `json:"access_token"`
	RefreshToken string                  `json:"refresh_token"`
	Identity     controlbackend.Identity `json:"identity"`
}

func SaveSession(ctx context.Context, store credentials.Store, session Session) error {
	if store == nil {
		return fmt.Errorf("credentials store is not configured")
	}
	if session.AccessToken == "" || session.RefreshToken == "" {
		return fmt.Errorf("both access and refresh token are required")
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
		if errors.Is(err, credentials.ErrNotFound) {
			return Session{}, credentials.ErrNotFound
		}
		return Session{}, fmt.Errorf("load session: %w", err)
	}

	var session Session
	if err := json.Unmarshal([]byte(payload), &session); err != nil {
		return Session{}, fmt.Errorf("unmarshal session: %w", err)
	}

	return session, nil
}
