package runtime

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/un/portal/apps/agent-cli/internal/credentials"
)

const RuntimeCursorStoreKey = "agent/runtime-cursor"

var ErrInvalidSubscriptionCursor = errors.New("invalid subscription cursor")

type SubscriptionCursorStore interface {
	Load(ctx context.Context) (string, error)
	Save(ctx context.Context, cursor string) error
}

type CredentialCursorStore struct {
	Store credentials.Store
	Key   string
}

func NewCredentialCursorStore(store credentials.Store) *CredentialCursorStore {
	return &CredentialCursorStore{Store: store, Key: RuntimeCursorStoreKey}
}

func (s *CredentialCursorStore) Load(ctx context.Context) (string, error) {
	if s == nil || s.Store == nil {
		return "", nil
	}

	key := strings.TrimSpace(s.Key)
	if key == "" {
		key = RuntimeCursorStoreKey
	}

	raw, err := s.Store.Load(ctx, key)
	if err != nil {
		if errors.Is(err, credentials.ErrNotFound) {
			return "", nil
		}
		return "", fmt.Errorf("load subscription cursor: %w", err)
	}

	cursor := strings.TrimSpace(raw)
	if cursor == "" {
		return "", nil
	}

	version, parseErr := strconv.ParseUint(cursor, 10, 64)
	if parseErr != nil || version == 0 {
		_ = s.Store.Delete(ctx, key)
		return "", ErrInvalidSubscriptionCursor
	}

	return strconv.FormatUint(version, 10), nil
}

func (s *CredentialCursorStore) Save(ctx context.Context, cursor string) error {
	if s == nil || s.Store == nil {
		return nil
	}

	key := strings.TrimSpace(s.Key)
	if key == "" {
		key = RuntimeCursorStoreKey
	}

	cursor = strings.TrimSpace(cursor)
	if cursor == "" {
		err := s.Store.Delete(ctx, key)
		if err != nil && !errors.Is(err, credentials.ErrNotFound) {
			return fmt.Errorf("clear subscription cursor: %w", err)
		}
		return nil
	}

	version, err := strconv.ParseUint(cursor, 10, 64)
	if err != nil || version == 0 {
		return ErrInvalidSubscriptionCursor
	}

	if err := s.Store.Save(ctx, key, strconv.FormatUint(version, 10)); err != nil {
		return fmt.Errorf("save subscription cursor: %w", err)
	}

	return nil
}
