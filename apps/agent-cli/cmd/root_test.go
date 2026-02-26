package cmd

import (
	"bytes"
	"context"
	"strings"
	"testing"
)

func TestExecutePrintsHelpWithNoArgs(t *testing.T) {
	var out bytes.Buffer
	var errOut bytes.Buffer

	code := Execute(context.Background(), nil, &out, &errOut, DefaultDeps())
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
		{"run-client"},
		{"run-server"},
		{"status"},
		{"diagnostics"},
	}

	for _, command := range commands {
		t.Run(command[0], func(t *testing.T) {
			var out bytes.Buffer
			var errOut bytes.Buffer
			code := Execute(context.Background(), command, &out, &errOut, DefaultDeps())
			if code != 0 {
				t.Fatalf("expected exit 0, got %d with stderr=%q", code, errOut.String())
			}
		})
	}
}

func TestExecuteUnknownCommand(t *testing.T) {
	var out bytes.Buffer
	var errOut bytes.Buffer

	code := Execute(context.Background(), []string{"wat"}, &out, &errOut, DefaultDeps())
	if code != 2 {
		t.Fatalf("expected exit 2, got %d", code)
	}
	if !strings.Contains(errOut.String(), "unknown command") {
		t.Fatalf("expected unknown command error, got %q", errOut.String())
	}
}
