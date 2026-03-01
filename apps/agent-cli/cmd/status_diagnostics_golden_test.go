package cmd

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"testing"
)

var diagnosticsBundleIDPattern = regexp.MustCompile(`id=diag_[0-9]+`)
var diagnosticsGeneratedAtPattern = regexp.MustCompile(`generated_at=[0-9TZ:\-]+`)
var statusLatencyPattern = regexp.MustCompile(`latency_ms=[0-9]+`)

func TestStatusDiagnosticsGoldenOutputs(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		args      []string
		golden    string
		normalize func(t *testing.T, raw []byte) []byte
	}{
		{
			name:      "status json",
			args:      []string{"status", "--format", "json"},
			golden:    "status-json.golden",
			normalize: normalizeStatusJSONOutput,
		},
		{
			name:      "status human",
			args:      []string{"status", "--format", "human"},
			golden:    "status-human.golden",
			normalize: normalizeStatusHumanOutput,
		},
		{
			name:      "diagnostics json",
			args:      []string{"diagnostics", "--format", "json"},
			golden:    "diagnostics-json.golden",
			normalize: normalizeDiagnosticsJSONOutput,
		},
		{
			name:      "diagnostics human",
			args:      []string{"diagnostics", "--format", "human"},
			golden:    "diagnostics-human.golden",
			normalize: normalizeDiagnosticsHumanOutput,
		},
	}

	for _, tc := range tests {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			deps := newStatusDeps(t)
			var out bytes.Buffer
			var errOut bytes.Buffer

			code := Execute(context.Background(), tc.args, &out, &errOut, deps)
			if code != ExitCodeSuccess {
				t.Fatalf("run %v: code=%d stderr=%q", tc.args, code, errOut.String())
			}

			raw := out.Bytes()
			assertNoKnownSecretLeak(t, raw)

			normalized := tc.normalize(t, raw)
			assertGolden(t, tc.golden, normalized)
		})
	}
}

func TestStatusJSONCompatibilityRequiredPaths(t *testing.T) {
	t.Parallel()

	payload := runJSONCommand(t, []string{"status", "--format", "json"})
	if payload["schema_version"] != statusSchemaVersion {
		t.Fatalf("unexpected status schema_version: %v", payload["schema_version"])
	}

	paths := map[string]struct{}{}
	collectJSONPaths(payload, "", paths)
	required := []string{
		"schema_version",
		"generated_at",
		"overall",
		"auth",
		"auth.state",
		"auth.subject",
		"auth.org_id",
		"enrollment",
		"enrollment.state",
		"enrollment.node_id",
		"enrollment.network_id",
		"control_backend",
		"control_backend.mode",
		"control_backend.endpoint",
		"control_backend.last_health",
		"control_backend.latency_ms",
		"runtime",
		"runtime.mode",
		"runtime.connection_state",
		"runtime.reconnect",
		"runtime.reconnect.attempts_total",
		"runtime.streams",
		"runtime.streams.active",
		"runtime.streams.draining",
		"runtime.health",
		"runtime.health.backend",
		"runtime.health.backend.ready",
		"runtime.health.binds",
		"runtime.health.binds.conflict_count",
		"runtime.health.lease",
		"runtime.health.lease.renew_success_total",
		"runtime.health.subscription",
		"runtime.health.last_cursor",
		"mappings",
		"mappings.total",
		"mappings.active_ports",
		"mappings.conflicts",
		"checks",
		"checks[]",
		"checks[].name",
		"checks[].status",
		"checks[].message",
	}
	assertRequiredPaths(t, "status", required, paths)
}

func TestDiagnosticsJSONCompatibilityRequiredPaths(t *testing.T) {
	t.Parallel()

	payload := runJSONCommand(t, []string{"diagnostics", "--format", "json"})
	if payload["schema_version"] != diagnosticsSchemaVersion {
		t.Fatalf("unexpected diagnostics schema_version: %v", payload["schema_version"])
	}

	paths := map[string]struct{}{}
	collectJSONPaths(payload, "", paths)
	required := []string{
		"schema_version",
		"generated_at",
		"bundle_id",
		"status_snapshot",
		"status_snapshot.schema_version",
		"status_snapshot.overall",
		"config",
		"config.agent_mode",
		"config.control_backend_mode",
		"config.relay_url",
		"config.fingerprints",
		"config.fingerprints.control_backend_token",
		"config.fingerprints.access_token",
		"config.fingerprints.refresh_token",
		"runtime_counters",
		"runtime_counters.reconnect_attempt_total",
		"runtime_counters.policy_deny_total",
		"runtime_counters.stream_open_total",
		"runtime_counters.stream_error_total",
		"recent_events",
		"redactions",
		"redactions[]",
		"redactions[].field",
		"redactions[].policy",
	}
	assertRequiredPaths(t, "diagnostics", required, paths)
}

func runJSONCommand(t *testing.T, args []string) map[string]any {
	t.Helper()

	deps := newStatusDeps(t)
	var out bytes.Buffer
	var errOut bytes.Buffer
	code := Execute(context.Background(), args, &out, &errOut, deps)
	if code != ExitCodeSuccess {
		t.Fatalf("run %v: code=%d stderr=%q", args, code, errOut.String())
	}

	decoded := map[string]any{}
	if err := json.Unmarshal(out.Bytes(), &decoded); err != nil {
		t.Fatalf("decode %v json: %v", args, err)
	}
	return decoded
}

func normalizeStatusJSONOutput(t *testing.T, raw []byte) []byte {
	t.Helper()

	decoded := map[string]any{}
	if err := json.Unmarshal(raw, &decoded); err != nil {
		t.Fatalf("decode status json: %v", err)
	}

	decoded["generated_at"] = "<generated_at>"
	if controlBackend, ok := decoded["control_backend"].(map[string]any); ok {
		controlBackend["latency_ms"] = 0
	}

	payload, err := json.MarshalIndent(decoded, "", "  ")
	if err != nil {
		t.Fatalf("marshal normalized status json: %v", err)
	}

	return append(payload, '\n')
}

func normalizeDiagnosticsJSONOutput(t *testing.T, raw []byte) []byte {
	t.Helper()

	decoded := map[string]any{}
	if err := json.Unmarshal(raw, &decoded); err != nil {
		t.Fatalf("decode diagnostics json: %v", err)
	}

	decoded["generated_at"] = "<generated_at>"
	decoded["bundle_id"] = "diag_<bundle_id>"
	if statusSnapshot, ok := decoded["status_snapshot"].(map[string]any); ok {
		statusSnapshot["generated_at"] = "<generated_at>"
		if controlBackend, ok := statusSnapshot["control_backend"].(map[string]any); ok {
			controlBackend["latency_ms"] = 0
		}
	}

	payload, err := json.MarshalIndent(decoded, "", "  ")
	if err != nil {
		t.Fatalf("marshal normalized diagnostics json: %v", err)
	}

	return append(payload, '\n')
}

func normalizeStatusHumanOutput(_ *testing.T, raw []byte) []byte {
	normalized := statusLatencyPattern.ReplaceAllString(string(raw), "latency_ms=<latency_ms>")
	return []byte(normalized)
}

func normalizeDiagnosticsHumanOutput(_ *testing.T, raw []byte) []byte {
	normalized := diagnosticsBundleIDPattern.ReplaceAllString(string(raw), "id=diag_<bundle_id>")
	normalized = diagnosticsGeneratedAtPattern.ReplaceAllString(normalized, "generated_at=<generated_at>")
	normalized = statusLatencyPattern.ReplaceAllString(normalized, "latency_ms=<latency_ms>")
	return []byte(normalized)
}

func assertNoKnownSecretLeak(t *testing.T, output []byte) {
	t.Helper()

	for _, secret := range []string{"control-secret-token", "access-1", "refresh-1"} {
		if bytes.Contains(output, []byte(secret)) {
			t.Fatalf("output leaked secret %q", secret)
		}
	}
}

func assertGolden(t *testing.T, name string, actual []byte) {
	t.Helper()

	goldenPath := filepath.Join("testdata", name)
	if os.Getenv("UPDATE_GOLDEN") == "1" {
		if err := os.MkdirAll(filepath.Dir(goldenPath), 0o755); err != nil {
			t.Fatalf("create golden directory: %v", err)
		}
		if err := os.WriteFile(goldenPath, actual, 0o644); err != nil {
			t.Fatalf("write golden %s: %v", name, err)
		}
	}

	expected, err := os.ReadFile(goldenPath)
	if err != nil {
		t.Fatalf("read golden %s: %v", name, err)
	}

	if !bytes.Equal(expected, actual) {
		t.Fatalf("golden mismatch for %s\n--- expected ---\n%s\n--- actual ---\n%s", name, string(expected), string(actual))
	}
}

func collectJSONPaths(value any, prefix string, out map[string]struct{}) {
	switch typed := value.(type) {
	case map[string]any:
		for key, child := range typed {
			next := key
			if prefix != "" {
				next = prefix + "." + key
			}
			out[next] = struct{}{}
			collectJSONPaths(child, next, out)
		}
	case []any:
		if prefix == "" {
			return
		}
		arrayPath := prefix + "[]"
		out[arrayPath] = struct{}{}
		for _, item := range typed {
			collectJSONPaths(item, arrayPath, out)
		}
	}
}

func assertRequiredPaths(t *testing.T, surface string, required []string, actual map[string]struct{}) {
	t.Helper()

	missing := []string{}
	for _, path := range required {
		if _, ok := actual[path]; !ok {
			missing = append(missing, path)
		}
	}

	if len(missing) > 0 {
		t.Fatalf("%s compatibility break: missing required paths %v (bump schema version before removing machine-readable fields)", surface, missing)
	}
}
