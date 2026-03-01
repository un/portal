package cmd

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/url"
	"sort"
	"strings"
	"time"

	"github.com/un/portal/apps/agent-cli/internal/auth"
	"github.com/un/portal/apps/agent-cli/internal/credentials"
	"github.com/un/portal/apps/agent-cli/internal/enroll"
	runtimepkg "github.com/un/portal/apps/agent-cli/internal/runtime"
	controlbackend "github.com/un/portal/packages/control-backend"
	backendruntime "github.com/un/portal/packages/control-backend/runtime"
)

const (
	statusSchemaVersion      = "agent.status.v1"
	diagnosticsSchemaVersion = "agent.diagnostics.v1"
)

type statusOutput struct {
	SchemaVersion  string               `json:"schema_version"`
	GeneratedAt    time.Time            `json:"generated_at"`
	Overall        string               `json:"overall"`
	Auth           statusAuth           `json:"auth"`
	Enrollment     statusEnrollment     `json:"enrollment"`
	ControlBackend statusControlBackend `json:"control_backend"`
	Runtime        statusRuntime        `json:"runtime"`
	Mappings       statusMappings       `json:"mappings"`
	Checks         []statusCheck        `json:"checks"`
}

type statusAuth struct {
	State            string    `json:"state"`
	Subject          string    `json:"subject,omitempty"`
	OrgID            string    `json:"org_id,omitempty"`
	AccessExpiresAt  time.Time `json:"access_expires_at,omitempty"`
	RefreshExpiresAt time.Time `json:"refresh_expires_at,omitempty"`
}

type statusEnrollment struct {
	State     string `json:"state"`
	NodeID    string `json:"node_id,omitempty"`
	NetworkID string `json:"network_id,omitempty"`
}

type statusControlBackend struct {
	Mode       string `json:"mode"`
	Endpoint   string `json:"endpoint"`
	LastHealth string `json:"last_health"`
	LatencyMS  int64  `json:"latency_ms"`
}

type statusRuntime struct {
	Mode            string              `json:"mode"`
	ConnectionState string              `json:"connection_state"`
	Reconnect       statusReconnect     `json:"reconnect"`
	Streams         statusStreams       `json:"streams"`
	Health          statusRuntimeHealth `json:"health,omitempty"`
}

type statusRuntimeHealth struct {
	Backend      statusRuntimeComponent `json:"backend"`
	Binds        statusRuntimeBind      `json:"binds"`
	Lease        statusRuntimeLease     `json:"lease"`
	Subscription statusRuntimeComponent `json:"subscription"`
	LastCursor   string                 `json:"last_cursor,omitempty"`
	DrainReason  string                 `json:"drain_reason,omitempty"`
}

type statusRuntimeComponent struct {
	Ready    bool   `json:"ready"`
	Degraded bool   `json:"degraded"`
	Message  string `json:"message,omitempty"`
}

type statusRuntimeBind struct {
	statusRuntimeComponent
	ConflictCount int `json:"conflict_count"`
}

type statusRuntimeLease struct {
	statusRuntimeComponent
	RenewSuccessTotal int       `json:"renew_success_total"`
	RenewFailureTotal int       `json:"renew_failure_total"`
	LastRenewAt       time.Time `json:"last_renew_at,omitempty"`
}

type statusReconnect struct {
	AttemptsTotal int       `json:"attempts_total"`
	LastReason    string    `json:"last_reason,omitempty"`
	LastAttemptAt time.Time `json:"last_attempt_at,omitempty"`
}

type statusStreams struct {
	Active   int `json:"active"`
	Draining int `json:"draining"`
}

type statusMappings struct {
	Total       int `json:"total"`
	ActivePorts int `json:"active_ports"`
	Conflicts   int `json:"conflicts"`
}

type statusCheck struct {
	Name    string `json:"name"`
	Status  string `json:"status"`
	Message string `json:"message"`
}

func statusHandler(ctx context.Context, args []string, stdout, stderr io.Writer, deps Deps) error {
	fs := flag.NewFlagSet("status", flag.ContinueOnError)
	fs.SetOutput(stderr)
	format := fs.String("format", "human", "Output format: human or json")
	if err := fs.Parse(args); err != nil {
		return errUsage
	}

	mode := strings.ToLower(strings.TrimSpace(*format))
	if mode != "human" && mode != "json" {
		return errUsage
	}

	status, err := collectStatus(ctx, deps)
	if err != nil {
		return err
	}

	if mode == "json" {
		payload, marshalErr := json.MarshalIndent(status, "", "  ")
		if marshalErr != nil {
			return fmt.Errorf("marshal status json: %w", marshalErr)
		}
		_, _ = fmt.Fprintf(stdout, "%s\n", payload)
		return nil
	}

	writeStatusHuman(stdout, status)
	return nil
}

func collectStatus(ctx context.Context, deps Deps) (statusOutput, error) {
	now := time.Now().UTC()
	output := statusOutput{
		SchemaVersion: statusSchemaVersion,
		GeneratedAt:   now,
		Overall:       "ok",
		Auth:          statusAuth{State: "missing"},
		Enrollment:    statusEnrollment{State: "missing"},
		Runtime: statusRuntime{
			Mode:            runtimeModeFromDeps(deps),
			ConnectionState: string(controlbackend.StateDisconnected),
			Reconnect:       statusReconnect{AttemptsTotal: 0},
			Streams:         statusStreams{Active: 0, Draining: 0},
		},
		ControlBackend: statusControlBackend{
			Mode:       string(deps.BackendConfig.Mode),
			Endpoint:   sanitizeEndpoint(deps.BackendConfig.Endpoint),
			LastHealth: "unknown",
		},
		Mappings: statusMappings{},
		Checks:   []statusCheck{},
	}

	if deps.InitError != nil {
		output.Checks = append(output.Checks, statusCheck{Name: "init", Status: "fail", Message: deps.InitError.Error()})
	}

	runtimeHealth, healthFound, healthErr := runtimepkg.LoadRuntimeHealth(ctx, deps.CredentialStore)
	if healthErr != nil {
		output.Checks = append(output.Checks, statusCheck{Name: "runtime-health", Status: "warn", Message: healthErr.Error()})
	}
	if healthFound {
		output.Runtime.Mode = runtimeHealth.Mode
		output.Runtime.ConnectionState = runtimeHealth.ConnectionState
		output.Runtime.Reconnect = statusReconnect{
			AttemptsTotal: runtimeHealth.Reconnect.AttemptsTotal,
			LastReason:    runtimeHealth.Reconnect.LastReason,
			LastAttemptAt: runtimeHealth.Reconnect.LastAttemptAt,
		}
		output.Runtime.Streams = statusStreams{Active: runtimeHealth.Streams.Active, Draining: runtimeHealth.Streams.Draining}
		output.Runtime.Health = statusRuntimeHealth{
			Backend:      statusRuntimeComponent{Ready: runtimeHealth.Backend.Ready, Degraded: runtimeHealth.Backend.Degraded, Message: runtimeHealth.Backend.Message},
			Binds:        statusRuntimeBind{statusRuntimeComponent: statusRuntimeComponent{Ready: runtimeHealth.Binds.Ready, Degraded: runtimeHealth.Binds.Degraded, Message: runtimeHealth.Binds.Message}, ConflictCount: runtimeHealth.Binds.ConflictCount},
			Lease:        statusRuntimeLease{statusRuntimeComponent: statusRuntimeComponent{Ready: runtimeHealth.Lease.Ready, Degraded: runtimeHealth.Lease.Degraded, Message: runtimeHealth.Lease.Message}, RenewSuccessTotal: runtimeHealth.Lease.RenewSuccessTotal, RenewFailureTotal: runtimeHealth.Lease.RenewFailureTotal, LastRenewAt: runtimeHealth.Lease.LastRenewAt},
			Subscription: statusRuntimeComponent{Ready: runtimeHealth.Subscription.Ready, Degraded: runtimeHealth.Subscription.Degraded, Message: runtimeHealth.Subscription.Message},
			LastCursor:   runtimeHealth.LastCursor,
			DrainReason:  runtimeHealth.DrainReason,
		}
		output.Mappings.Conflicts = runtimeHealth.Binds.ConflictCount

		output.Checks = append(output.Checks,
			statusCheck{Name: "runtime-backend", Status: componentCheckStatus(runtimeHealth.Backend.Ready, runtimeHealth.Backend.Degraded), Message: componentCheckMessage(runtimeHealth.Backend.Message, "runtime backend")},
			statusCheck{Name: "runtime-binds", Status: componentCheckStatus(runtimeHealth.Binds.Ready, runtimeHealth.Binds.Degraded), Message: componentCheckMessage(runtimeHealth.Binds.Message, "runtime binds")},
			statusCheck{Name: "runtime-lease", Status: componentCheckStatus(runtimeHealth.Lease.Ready, runtimeHealth.Lease.Degraded), Message: componentCheckMessage(runtimeHealth.Lease.Message, "runtime lease")},
			statusCheck{Name: "runtime-subscription", Status: componentCheckStatus(runtimeHealth.Subscription.Ready, runtimeHealth.Subscription.Degraded), Message: componentCheckMessage(runtimeHealth.Subscription.Message, "runtime subscription")},
		)
	}

	session, sessionErr := auth.LoadSession(ctx, deps.CredentialStore)
	knownSecrets := []string{}
	if token := strings.TrimSpace(deps.BackendConfig.ControlToken); token != "" {
		knownSecrets = append(knownSecrets, token)
	}
	if sessionErr == nil {
		knownSecrets = append(knownSecrets, session.AccessToken, session.RefreshToken)
		output.Auth.State = "active"
		output.Auth.Subject = session.Identity.Subject
		output.Auth.OrgID = session.Identity.OrgID
		output.Auth.AccessExpiresAt = session.AccessExpiresAt
		output.Auth.RefreshExpiresAt = session.RefreshExpiresAt

		if deps.AuthProvider != nil {
			identity, validateErr := deps.AuthProvider.ValidateSession(ctx, session.AccessToken)
			if validateErr != nil {
				output.Auth.State = authStateFromError(validateErr)
				output.Checks = append(output.Checks, statusCheck{Name: "auth-session", Status: "fail", Message: validateErr.Error()})
			} else {
				output.Auth.Subject = identity.Subject
				output.Auth.OrgID = identity.OrgID
				output.Checks = append(output.Checks, statusCheck{Name: "auth-session", Status: "ok", Message: "session valid"})
			}
		} else {
			output.Checks = append(output.Checks, statusCheck{Name: "auth-session", Status: "warn", Message: "auth provider not configured"})
		}
	} else {
		if !errors.Is(sessionErr, credentials.ErrNotFound) {
			output.Checks = append(output.Checks, statusCheck{Name: "auth-session", Status: "fail", Message: sessionErr.Error()})
		} else {
			output.Checks = append(output.Checks, statusCheck{Name: "auth-session", Status: "warn", Message: "no persisted session"})
		}
	}

	identity, identityErr := enroll.LoadIdentity(ctx, deps.CredentialStore)
	if identityErr == nil {
		output.Enrollment.State = "active"
		output.Enrollment.NodeID = identity.NodeID
		output.Enrollment.NetworkID = identity.NetworkID
		output.Checks = append(output.Checks, statusCheck{Name: "enrollment", Status: "ok", Message: "node identity present"})
	} else {
		if !errors.Is(identityErr, credentials.ErrNotFound) {
			output.Checks = append(output.Checks, statusCheck{Name: "enrollment", Status: "fail", Message: identityErr.Error()})
		} else {
			output.Checks = append(output.Checks, statusCheck{Name: "enrollment", Status: "warn", Message: "node identity not enrolled"})
		}
	}

	if deps.ControlBackend != nil {
		probeToken := strings.TrimSpace(deps.BackendConfig.ControlToken)
		started := time.Now()
		healthStatus, probeErr := controlbackend.ProbeHealth(ctx, deps.ControlBackend, probeToken)
		output.ControlBackend.LatencyMS = time.Since(started).Milliseconds()
		if probeErr != nil {
			output.ControlBackend.LastHealth = "error"
			output.Checks = append(output.Checks, statusCheck{Name: "control-backend", Status: "fail", Message: probeErr.Error()})
		} else {
			if healthStatus.Healthy {
				output.ControlBackend.LastHealth = "ok"
				output.Checks = append(output.Checks, statusCheck{Name: "control-backend", Status: "ok", Message: "backend reachable"})
			} else {
				output.ControlBackend.LastHealth = "degraded"
				output.Checks = append(output.Checks, statusCheck{Name: "control-backend", Status: "warn", Message: "backend reachable but unauthenticated"})
			}
		}

		if output.Enrollment.State == "active" {
			scope := controlbackend.SubscriptionScope{OrgID: identity.OrgID, NetworkID: identity.NetworkID, NodeID: identity.NodeID}
			ports, listErr := deps.ControlBackend.ListActivePorts(ctx, scope)
			if listErr != nil {
				output.Checks = append(output.Checks, statusCheck{Name: "active-mappings", Status: "warn", Message: listErr.Error()})
			} else {
				output.Mappings.Total = len(ports)
				output.Mappings.ActivePorts = len(ports)
				output.Checks = append(output.Checks, statusCheck{Name: "active-mappings", Status: "ok", Message: fmt.Sprintf("%d active mappings", len(ports))})
			}
		}
	} else {
		output.Checks = append(output.Checks, statusCheck{Name: "control-backend", Status: "fail", Message: "control backend is not configured"})
	}

	for i := range output.Checks {
		output.Checks[i].Message = redactSensitiveText(output.Checks[i].Message, knownSecrets...)
	}

	failCount := 0
	warnCount := 0
	for _, check := range output.Checks {
		switch check.Status {
		case "fail":
			failCount++
		case "warn":
			warnCount++
		}
	}
	switch {
	case failCount > 0:
		output.Overall = "error"
	case warnCount > 0:
		output.Overall = "degraded"
	default:
		output.Overall = "ok"
	}

	return output, nil
}

func writeStatusHuman(w io.Writer, status statusOutput) {
	_, _ = fmt.Fprintf(w, "Overall\n  %s\n\n", strings.ToUpper(status.Overall))

	_, _ = fmt.Fprintf(w, "Auth\n  state=%s subject=%s org=%s access_expires_at=%s refresh_expires_at=%s\n\n",
		status.Auth.State,
		emptyDash(status.Auth.Subject),
		emptyDash(status.Auth.OrgID),
		formatTimeOrDash(status.Auth.AccessExpiresAt),
		formatTimeOrDash(status.Auth.RefreshExpiresAt),
	)

	_, _ = fmt.Fprintf(w, "Enrollment\n  state=%s node=%s network=%s\n\n",
		status.Enrollment.State,
		emptyDash(status.Enrollment.NodeID),
		emptyDash(status.Enrollment.NetworkID),
	)

	_, _ = fmt.Fprintf(w, "Control Backend\n  mode=%s endpoint=%s health=%s latency_ms=%d\n\n",
		emptyDash(status.ControlBackend.Mode),
		emptyDash(status.ControlBackend.Endpoint),
		status.ControlBackend.LastHealth,
		status.ControlBackend.LatencyMS,
	)

	_, _ = fmt.Fprintf(w, "Runtime\n  mode=%s connection_state=%s streams_active=%d streams_draining=%d reconnect_attempts=%d\n\n",
		emptyDash(status.Runtime.Mode),
		emptyDash(status.Runtime.ConnectionState),
		status.Runtime.Streams.Active,
		status.Runtime.Streams.Draining,
		status.Runtime.Reconnect.AttemptsTotal,
	)

	checks := append([]statusCheck{}, status.Checks...)
	sort.SliceStable(checks, func(i, j int) bool {
		return checkRank(checks[i].Status) < checkRank(checks[j].Status)
	})
	_, _ = io.WriteString(w, "Checks\n")
	for _, check := range checks {
		_, _ = fmt.Fprintf(w, "  - [%s] %s: %s\n", strings.ToUpper(check.Status), check.Name, check.Message)
	}
}

func checkRank(value string) int {
	switch value {
	case "fail":
		return 0
	case "warn":
		return 1
	default:
		return 2
	}
}

func runtimeModeFromDeps(deps Deps) string {
	mode := strings.ToLower(strings.TrimSpace(deps.AgentMode))
	if mode == "" {
		mode = "client"
	}
	if mode != "client" && mode != "server" {
		return "client"
	}
	return mode
}

func sanitizeEndpoint(endpoint string) string {
	endpoint = strings.TrimSpace(endpoint)
	if endpoint == "" {
		return ""
	}
	parsed, err := url.Parse(endpoint)
	if err != nil {
		return endpoint
	}
	parsed.User = nil
	parsed.RawQuery = ""
	return parsed.String()
}

func authStateFromError(err error) string {
	var backendErr *controlbackend.BackendError
	if errors.As(err, &backendErr) {
		switch backendErr.Code {
		case controlbackend.ErrorAuthExpiredToken:
			return "expired"
		case controlbackend.ErrorAuthInvalidToken:
			return "revoked"
		}
	}
	return "error"
}

func modeString(mode backendruntime.Mode) string {
	if mode == "" {
		return "unknown"
	}
	return string(mode)
}

func emptyDash(value string) string {
	if strings.TrimSpace(value) == "" {
		return "-"
	}
	return value
}

func formatTimeOrDash(value time.Time) string {
	if value.IsZero() {
		return "-"
	}
	return value.UTC().Format(time.RFC3339)
}

func componentCheckStatus(ready bool, degraded bool) string {
	if ready && !degraded {
		return "ok"
	}
	if degraded {
		return "warn"
	}
	return "fail"
}

func componentCheckMessage(message string, fallback string) string {
	message = strings.TrimSpace(message)
	if message != "" {
		return message
	}
	return fallback
}
