package cmd

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"sort"
	"strings"
	"time"

	"github.com/un/portal/apps/agent-cli/internal/auth"
	"github.com/un/portal/apps/agent-cli/internal/credentials"
)

type diagnosticsOutput struct {
	SchemaVersion   string              `json:"schema_version"`
	GeneratedAt     time.Time           `json:"generated_at"`
	BundleID        string              `json:"bundle_id"`
	StatusSnapshot  statusOutput        `json:"status_snapshot"`
	Config          diagnosticsConfig   `json:"config"`
	RuntimeCounters diagnosticsCounters `json:"runtime_counters"`
	RecentEvents    []diagnosticsEvent  `json:"recent_events"`
	Redactions      []redactionEntry    `json:"redactions"`
}

type diagnosticsConfig struct {
	AgentMode          string            `json:"agent_mode"`
	ControlBackendMode string            `json:"control_backend_mode"`
	RelayURL           string            `json:"relay_url"`
	Fingerprints       map[string]string `json:"fingerprints"`
}

type diagnosticsCounters struct {
	ReconnectAttemptTotal int `json:"reconnect_attempt_total"`
	PolicyDenyTotal       int `json:"policy_deny_total"`
	StreamOpenTotal       int `json:"stream_open_total"`
	StreamErrorTotal      int `json:"stream_error_total"`
}

type diagnosticsEvent struct {
	TS        time.Time         `json:"ts"`
	Component string            `json:"component"`
	Event     string            `json:"event"`
	Level     string            `json:"level"`
	Fields    map[string]string `json:"fields"`
}

type redactionEntry struct {
	Field  string `json:"field"`
	Policy string `json:"policy"`
}

func diagnosticsHandler(ctx context.Context, args []string, stdout, stderr io.Writer, deps Deps) error {
	fs := flag.NewFlagSet("diagnostics", flag.ContinueOnError)
	fs.SetOutput(stderr)
	format := fs.String("format", "human", "Output format: human or json")
	outputPath := fs.String("output", "", "Optional file path for diagnostics.json")
	unsafeNoRedact := fs.Bool("unsafe-no-redact", false, "Include raw secret values in local debug output")
	if err := fs.Parse(args); err != nil {
		return errUsage
	}

	mode := strings.ToLower(strings.TrimSpace(*format))
	if mode != "human" && mode != "json" {
		return errUsage
	}

	bundle, err := collectDiagnostics(ctx, deps, *unsafeNoRedact)
	if err != nil {
		return err
	}

	if path := strings.TrimSpace(*outputPath); path != "" {
		payload, marshalErr := json.MarshalIndent(bundle, "", "  ")
		if marshalErr != nil {
			return fmt.Errorf("marshal diagnostics for output: %w", marshalErr)
		}
		if writeErr := os.WriteFile(path, append(payload, '\n'), 0o600); writeErr != nil {
			return fmt.Errorf("write diagnostics output: %w", writeErr)
		}
	}

	if mode == "json" {
		payload, marshalErr := json.MarshalIndent(bundle, "", "  ")
		if marshalErr != nil {
			return fmt.Errorf("marshal diagnostics json: %w", marshalErr)
		}
		_, _ = fmt.Fprintf(stdout, "%s\n", payload)
		return nil
	}

	writeDiagnosticsHuman(stdout, bundle, strings.TrimSpace(*outputPath))
	return nil
}

func collectDiagnostics(ctx context.Context, deps Deps, unsafeNoRedact bool) (diagnosticsOutput, error) {
	status, err := collectStatus(ctx, deps)
	if err != nil {
		return diagnosticsOutput{}, err
	}

	bundle := diagnosticsOutput{
		SchemaVersion:  diagnosticsSchemaVersion,
		GeneratedAt:    time.Now().UTC(),
		BundleID:       fmt.Sprintf("diag_%d", time.Now().UnixNano()),
		StatusSnapshot: status,
		Config: diagnosticsConfig{
			AgentMode:          runtimeModeFromDeps(deps),
			ControlBackendMode: modeString(deps.BackendConfig.Mode),
			RelayURL:           sanitizeEndpoint(deps.RelayURL),
			Fingerprints:       map[string]string{},
		},
		RuntimeCounters: diagnosticsCounters{},
		RecentEvents:    []diagnosticsEvent{},
		Redactions:      []redactionEntry{},
	}

	if token := strings.TrimSpace(deps.BackendConfig.ControlToken); token != "" {
		field := "config.control_backend_token"
		if unsafeNoRedact {
			bundle.Config.Fingerprints["control_backend_token"] = token
			bundle.Redactions = append(bundle.Redactions, redactionEntry{Field: field, Policy: "unsafe_raw"})
		} else {
			bundle.Config.Fingerprints["control_backend_token"] = fingerprintToken(token)
			bundle.Redactions = append(bundle.Redactions, redactionEntry{Field: field, Policy: "hash_only"})
		}
	}

	if deps.CredentialStore != nil {
		session, sessionErr := auth.LoadSession(ctx, deps.CredentialStore)
		if sessionErr == nil {
			if unsafeNoRedact {
				bundle.Config.Fingerprints["access_token"] = session.AccessToken
				bundle.Config.Fingerprints["refresh_token"] = session.RefreshToken
				bundle.Redactions = append(bundle.Redactions,
					redactionEntry{Field: "config.access_token", Policy: "unsafe_raw"},
					redactionEntry{Field: "config.refresh_token", Policy: "unsafe_raw"},
				)
			} else {
				bundle.Config.Fingerprints["access_token"] = fingerprintToken(session.AccessToken)
				bundle.Config.Fingerprints["refresh_token"] = fingerprintToken(session.RefreshToken)
				bundle.Redactions = append(bundle.Redactions,
					redactionEntry{Field: "config.access_token", Policy: "hash_only"},
					redactionEntry{Field: "config.refresh_token", Policy: "hash_only"},
				)
			}
		} else if !errorsIsNotFound(sessionErr) {
			bundle.RecentEvents = append(bundle.RecentEvents, diagnosticsEvent{
				TS:        time.Now().UTC(),
				Component: "auth",
				Event:     "session.load.error",
				Level:     "warning",
				Fields: map[string]string{
					"error": sessionErr.Error(),
				},
			})
		}
	}

	return bundle, nil
}

func writeDiagnosticsHuman(w io.Writer, bundle diagnosticsOutput, outputPath string) {
	location := "stdout"
	if outputPath != "" {
		location = outputPath
	}

	_, _ = fmt.Fprintf(w, "Bundle\n  id=%s generated_at=%s output=%s\n\n",
		bundle.BundleID,
		bundle.GeneratedAt.UTC().Format(time.RFC3339),
		location,
	)

	_, _ = fmt.Fprintf(w, "Status Snapshot\n  overall=%s auth_state=%s enrollment_state=%s backend_health=%s\n\n",
		strings.ToUpper(bundle.StatusSnapshot.Overall),
		bundle.StatusSnapshot.Auth.State,
		bundle.StatusSnapshot.Enrollment.State,
		bundle.StatusSnapshot.ControlBackend.LastHealth,
	)

	_, _ = io.WriteString(w, "Config Fingerprints\n")
	if len(bundle.Config.Fingerprints) == 0 {
		_, _ = io.WriteString(w, "  - none\n\n")
	} else {
		keys := make([]string, 0, len(bundle.Config.Fingerprints))
		for key := range bundle.Config.Fingerprints {
			keys = append(keys, key)
		}
		sort.Strings(keys)
		for _, key := range keys {
			_, _ = fmt.Fprintf(w, "  - %s=%s\n", key, bundle.Config.Fingerprints[key])
		}
		_, _ = io.WriteString(w, "\n")
	}

	_, _ = fmt.Fprintf(w, "Runtime Counters\n  reconnect_attempt_total=%d policy_deny_total=%d stream_open_total=%d stream_error_total=%d\n\n",
		bundle.RuntimeCounters.ReconnectAttemptTotal,
		bundle.RuntimeCounters.PolicyDenyTotal,
		bundle.RuntimeCounters.StreamOpenTotal,
		bundle.RuntimeCounters.StreamErrorTotal,
	)

	_, _ = io.WriteString(w, "Recent Events\n")
	if len(bundle.RecentEvents) == 0 {
		_, _ = io.WriteString(w, "  - none\n\n")
	} else {
		for _, event := range bundle.RecentEvents {
			_, _ = fmt.Fprintf(w, "  - [%s] %s.%s %s\n", strings.ToUpper(event.Level), event.Component, event.Event, event.TS.UTC().Format(time.RFC3339))
		}
		_, _ = io.WriteString(w, "\n")
	}

	_, _ = io.WriteString(w, "Redaction Summary\n")
	if len(bundle.Redactions) == 0 {
		_, _ = io.WriteString(w, "  - none\n")
		return
	}
	for _, redaction := range bundle.Redactions {
		_, _ = fmt.Fprintf(w, "  - %s (%s)\n", redaction.Field, redaction.Policy)
	}
}

func fingerprintToken(value string) string {
	hash := sha256.Sum256([]byte(strings.TrimSpace(value)))
	return "sha256:" + hex.EncodeToString(hash[:8])
}

func errorsIsNotFound(err error) bool {
	return errors.Is(err, credentials.ErrNotFound)
}
