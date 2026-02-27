package cmd

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"github.com/remcode/l4-tunnel/apps/agent-cli/internal/auth"
	"github.com/remcode/l4-tunnel/apps/agent-cli/internal/credentials"
	"github.com/remcode/l4-tunnel/apps/agent-cli/internal/enroll"
	runtimepkg "github.com/remcode/l4-tunnel/apps/agent-cli/internal/runtime"
	controlbackend "github.com/remcode/l4-tunnel/packages/control-backend"
)

func testDeps(t *testing.T) Deps {
	t.Helper()
	store := credentials.NewMemoryStore()
	if err := auth.SaveSession(context.Background(), store, auth.Session{AccessToken: "access", RefreshToken: "refresh", Identity: controlbackend.Identity{OrgID: "org-test", Subject: "subject-test", NodeID: "node-test"}}); err != nil {
		t.Fatalf("seed session: %v", err)
	}
	if err := enroll.SaveIdentity(context.Background(), store, enroll.NodeIdentity{NodeID: "node-test", OrgID: "org-test", NetworkID: "net-test"}); err != nil {
		t.Fatalf("seed identity: %v", err)
	}
	return Deps{
		CredentialStore: store,
		AuthProvider:    auth.NewDemoProvider(),
		EnrollProvider:  enroll.NewDemoProvider(),
		ServerRuntime: &runtimepkg.ServerRuntime{
			Registry:          runtimepkg.NewMemoryServerSessionRegistry(),
			Source:            &runtimepkg.BlockingStreamSource{},
			Handler:           &runtimepkg.DiscardStreamHandler{},
			HeartbeatInterval: 5,
		},
		ClientRuntime: &runtimepkg.ClientRuntime{
			ControlPlane: &runtimepkg.StaticControlPlane{},
			BindManager:  &runtimepkg.NoopBindManager{},
			SyncInterval: 5,
		},
	}
}

func TestExecutePrintsHelpWithNoArgs(t *testing.T) {
	var out bytes.Buffer
	var errOut bytes.Buffer

	code := Execute(context.Background(), nil, &out, &errOut, testDeps(t))
	if code != 0 {
		t.Fatalf("expected exit 0, got %d", code)
	}

	text := out.String()
	for _, cmd := range []string{"login", "enroll", "run-client", "run-server", "status", "diagnostics"} {
		if !strings.Contains(text, cmd) {
			t.Fatalf("expected help to include %q, got %q", cmd, text)
		}
	}
}

func TestExecuteKnownCommandsParse(t *testing.T) {
	commands := [][]string{
		{"login", "--auth-code", "demo-code"},
		{"enroll", "--bootstrap-token", "demo-bootstrap"},
		{"run-client", "--dry-run"},
		{"run-server", "--dry-run"},
		{"status"},
		{"diagnostics"},
	}

	for _, command := range commands {
		t.Run(command[0], func(t *testing.T) {
			var out bytes.Buffer
			var errOut bytes.Buffer
			code := Execute(context.Background(), command, &out, &errOut, testDeps(t))
			if code != 0 {
				t.Fatalf("expected exit 0, got %d with stderr=%q", code, errOut.String())
			}
		})
	}
}

func TestExecuteUnknownCommand(t *testing.T) {
	var out bytes.Buffer
	var errOut bytes.Buffer

	code := Execute(context.Background(), []string{"wat"}, &out, &errOut, testDeps(t))
	if code != 2 {
		t.Fatalf("expected exit 2, got %d", code)
	}
	if !strings.Contains(errOut.String(), "unknown command") {
		t.Fatalf("expected unknown command error, got %q", errOut.String())
	}
}
