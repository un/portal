package credentials

import (
	"context"
	"errors"
	"fmt"
	"testing"
)

type fakeRunner struct {
	lastName string
	lastArgs []string
	output   []byte
	err      error
}

func (f *fakeRunner) Run(_ context.Context, name string, args ...string) ([]byte, error) {
	f.lastName = name
	f.lastArgs = append([]string{}, args...)
	return f.output, f.err
}

func TestKeychainLoadNotFound(t *testing.T) {
	runner := &fakeRunner{output: []byte("security: SecKeychainSearchCopyNext: The specified item could not be found in the keychain."), err: fmt.Errorf("exit status 44")}
	store := &KeychainStore{service: "svc", runner: runner}

	_, err := store.Load(context.Background(), "access-token")
	if !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}
}

func TestKeychainSaveUsesSecurityTool(t *testing.T) {
	runner := &fakeRunner{}
	store := &KeychainStore{service: "svc", runner: runner}

	if err := store.Save(context.Background(), "access-token", "s3cr3t"); err != nil {
		t.Fatalf("save failed: %v", err)
	}

	if runner.lastName != "security" {
		t.Fatalf("expected security command, got %q", runner.lastName)
	}
	if len(runner.lastArgs) == 0 || runner.lastArgs[0] != "add-generic-password" {
		t.Fatalf("unexpected args: %#v", runner.lastArgs)
	}
}
