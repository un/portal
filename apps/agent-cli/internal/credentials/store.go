package credentials

import (
	"context"
	"errors"
	"runtime"
)

var ErrNotFound = errors.New("credential not found")

type Store interface {
	Save(ctx context.Context, key, value string) error
	Load(ctx context.Context, key string) (string, error)
	Delete(ctx context.Context, key string) error
}

func NewDefaultStore(service string) Store {
	if runtime.GOOS == "darwin" {
		return NewKeychainStore(service)
	}
	return NewMemoryStore()
}
