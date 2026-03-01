package cmd

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"strings"
	"testing"

	"github.com/un/portal/apps/agent-cli/internal/auth"
	"github.com/un/portal/apps/agent-cli/internal/credentials"
	"github.com/un/portal/apps/agent-cli/internal/enroll"
	backendruntime "github.com/un/portal/packages/control-backend/runtime"
)

type integrationClientRunner struct{ called bool }

func (r *integrationClientRunner) Run(_ context.Context, _ auth.Session) error {
	r.called = true
	return nil
}

type integrationServerRunner struct{ called bool }

func (r *integrationServerRunner) Run(_ context.Context, _ enroll.NodeIdentity) error {
	r.called = true
	return nil
}

func TestCLIIntegrationMockFlow(t *testing.T) {
	deps := Deps{
		CredentialStore: credentials.NewMemoryStore(),
		AuthProvider:    auth.NewMockProvider(),
		EnrollProvider:  enroll.NewMockProvider(),
		ClientRuntime:   &integrationClientRunner{},
		ServerRuntime:   &integrationServerRunner{},
		ControlBackend:  &statusBackend{},
		BackendConfig: backendruntime.Config{
			Mode:         backendruntime.ModeMock,
			Endpoint:     "http://localhost:3210",
			ControlToken: "mock-control-token",
		},
		AgentMode: "client",
	}

	run := func(args ...string) (string, string, int) {
		t.Helper()
		var out bytes.Buffer
		var errOut bytes.Buffer
		code := Execute(context.Background(), args, &out, &errOut, deps)
		return out.String(), errOut.String(), code
	}

	_, loginErr, loginCode := run("login", "--auth-code", "mock-auth-code")
	if loginCode != ExitCodeSuccess {
		t.Fatalf("login failed code=%d stderr=%q", loginCode, loginErr)
	}

	_, enrollErr, enrollCode := run("enroll", "--bootstrap-token", "mock-bootstrap")
	if enrollCode != ExitCodeSuccess {
		t.Fatalf("enroll failed code=%d stderr=%q", enrollCode, enrollErr)
	}

	_, clientErr, clientCode := run("run-client", "--dry-run")
	if clientCode != ExitCodeSuccess {
		t.Fatalf("run-client dry-run failed code=%d stderr=%q", clientCode, clientErr)
	}

	_, serverErr, serverCode := run("run-server", "--dry-run")
	if serverCode != ExitCodeSuccess {
		t.Fatalf("run-server dry-run failed code=%d stderr=%q", serverCode, serverErr)
	}

	statusOut, statusErr, statusCode := run("status", "--format", "json")
	if statusCode != ExitCodeSuccess {
		t.Fatalf("status failed code=%d stderr=%q", statusCode, statusErr)
	}
	if !strings.Contains(statusOut, statusSchemaVersion) {
		t.Fatalf("expected status schema in output, got %q", statusOut)
	}

	diagOut, diagErr, diagCode := run("diagnostics", "--format", "json")
	if diagCode != ExitCodeSuccess {
		t.Fatalf("diagnostics failed code=%d stderr=%q", diagCode, diagErr)
	}
	if !strings.Contains(diagOut, diagnosticsSchemaVersion) {
		t.Fatalf("expected diagnostics schema in output, got %q", diagOut)
	}
}

func TestCLIIntegrationLiveModeEnvGated(t *testing.T) {
	if strings.TrimSpace(os.Getenv("LIVE_BACKEND_E2E")) != "1" {
		t.Skip("SKIP (live env not configured): LIVE_BACKEND_E2E is not set to 1")
	}
	if strings.TrimSpace(os.Getenv("LIVE_CONTROL_BACKEND_ENDPOINT")) == "" || strings.TrimSpace(os.Getenv("LIVE_CONTROL_BACKEND_TOKEN")) == "" {
		t.Skip("SKIP (live env not configured): LIVE_CONTROL_BACKEND_ENDPOINT and LIVE_CONTROL_BACKEND_TOKEN are required")
	}

	// The live command path is validated by env-gated suites. This test only
	// verifies the contract gating and command shape under live configuration.
	deps := DefaultDeps()
	var out bytes.Buffer
	var errOut bytes.Buffer
	code := Execute(context.Background(), []string{"status", "--format", "json"}, &out, &errOut, deps)
	if code != ExitCodeSuccess {
		t.Fatalf("live status command failed code=%d stderr=%q", code, errOut.String())
	}
	if !strings.Contains(out.String(), statusSchemaVersion) {
		t.Fatalf("expected status schema in live output, got %q", out.String())
	}

	var decoded statusOutput
	if err := json.Unmarshal(out.Bytes(), &decoded); err != nil {
		t.Fatalf("decode live status output: %v", err)
	}
	if decoded.ControlBackend.Mode != string(backendruntime.ModeLive) {
		t.Fatalf("expected live control backend mode, got %q", decoded.ControlBackend.Mode)
	}
	if decoded.ControlBackend.LastHealth != "ok" {
		t.Fatalf("expected live control backend health ok, got %q", decoded.ControlBackend.LastHealth)
	}
}
