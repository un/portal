package credentials

import (
	"bytes"
	"context"
	"fmt"
	"os/exec"
	"strings"
)

type commandRunner interface {
	Run(ctx context.Context, name string, args ...string) ([]byte, error)
}

type execRunner struct{}

func (execRunner) Run(ctx context.Context, name string, args ...string) ([]byte, error) {
	cmd := exec.CommandContext(ctx, name, args...)
	return cmd.CombinedOutput()
}

type KeychainStore struct {
	service string
	runner  commandRunner
}

func NewKeychainStore(service string) *KeychainStore {
	service = strings.TrimSpace(service)
	if service == "" {
		service = "l4-tunnel-agent"
	}
	return &KeychainStore{service: service, runner: execRunner{}}
}

func (s *KeychainStore) Save(ctx context.Context, key, value string) error {
	key = strings.TrimSpace(key)
	if key == "" {
		return fmt.Errorf("key is required")
	}
	if value == "" {
		return fmt.Errorf("value is required")
	}

	_, err := s.runner.Run(ctx, "security", "add-generic-password", "-U", "-a", key, "-s", s.service, "-w", value)
	if err != nil {
		return fmt.Errorf("save keychain secret: %w", err)
	}
	return nil
}

func (s *KeychainStore) Load(ctx context.Context, key string) (string, error) {
	key = strings.TrimSpace(key)
	if key == "" {
		return "", fmt.Errorf("key is required")
	}

	output, err := s.runner.Run(ctx, "security", "find-generic-password", "-a", key, "-s", s.service, "-w")
	if err != nil {
		if bytes.Contains(output, []byte("could not be found")) {
			return "", ErrNotFound
		}
		return "", fmt.Errorf("load keychain secret: %w", err)
	}

	return strings.TrimSpace(string(output)), nil
}

func (s *KeychainStore) Delete(ctx context.Context, key string) error {
	key = strings.TrimSpace(key)
	if key == "" {
		return fmt.Errorf("key is required")
	}

	output, err := s.runner.Run(ctx, "security", "delete-generic-password", "-a", key, "-s", s.service)
	if err != nil {
		if bytes.Contains(output, []byte("could not be found")) {
			return ErrNotFound
		}
		return fmt.Errorf("delete keychain secret: %w", err)
	}

	return nil
}
