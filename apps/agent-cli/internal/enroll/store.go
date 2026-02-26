package enroll

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/remcode/l4-tunnel/apps/agent-cli/internal/credentials"
)

const IdentityStoreKey = "agent/node-identity"

func SaveIdentity(ctx context.Context, store credentials.Store, identity NodeIdentity) error {
	if store == nil {
		return fmt.Errorf("credentials store is not configured")
	}
	if identity.NodeID == "" {
		return fmt.Errorf("node id is required")
	}

	payload, err := json.Marshal(identity)
	if err != nil {
		return fmt.Errorf("marshal node identity: %w", err)
	}

	if err := store.Save(ctx, IdentityStoreKey, string(payload)); err != nil {
		return fmt.Errorf("store node identity: %w", err)
	}

	return nil
}

func LoadIdentity(ctx context.Context, store credentials.Store) (NodeIdentity, error) {
	if store == nil {
		return NodeIdentity{}, fmt.Errorf("credentials store is not configured")
	}

	payload, err := store.Load(ctx, IdentityStoreKey)
	if err != nil {
		if errors.Is(err, credentials.ErrNotFound) {
			return NodeIdentity{}, credentials.ErrNotFound
		}
		return NodeIdentity{}, fmt.Errorf("load node identity: %w", err)
	}

	identity := NodeIdentity{}
	if err := json.Unmarshal([]byte(payload), &identity); err != nil {
		return NodeIdentity{}, fmt.Errorf("unmarshal node identity: %w", err)
	}

	return identity, nil
}
