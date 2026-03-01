package cmd

import (
	"context"
	"flag"
	"fmt"
	"io"
	"time"

	"github.com/un/portal/apps/agent-cli/internal/auth"
	"github.com/un/portal/apps/agent-cli/internal/enroll"
	runtimepkg "github.com/un/portal/apps/agent-cli/internal/runtime"
	controlbackend "github.com/un/portal/packages/control-backend"
)

func runClientHandler(ctx context.Context, args []string, stdout, stderr io.Writer, deps Deps) error {
	if deps.InitError != nil {
		return newCommandError("initialize dependencies", ExitCodePreflight, deps.InitError)
	}
	if deps.CredentialStore == nil {
		return newCommandError("credential storage is not configured", ExitCodePreflight, nil)
	}
	if deps.ClientRuntime == nil {
		return newCommandError("client runtime is not configured", ExitCodePreflight, nil)
	}
	if deps.AuthProvider == nil {
		return newCommandError("auth provider is not configured", ExitCodePreflight, nil)
	}

	fs := flag.NewFlagSet("run-client", flag.ContinueOnError)
	fs.SetOutput(stderr)
	dryRun := fs.Bool("dry-run", false, "Validate startup prerequisites and exit")
	if err := fs.Parse(args); err != nil {
		return errUsage
	}

	session, err := auth.LoadSession(ctx, deps.CredentialStore)
	if err != nil {
		return newCommandError("load login session", ExitCodeAuth, err)
	}

	now := time.Now().UTC()
	session, _, err = auth.EnsureRefreshedSession(ctx, deps.AuthProvider, deps.CredentialStore, session, now, 120*time.Second)
	if err != nil {
		return err
	}

	identity, err := deps.AuthProvider.ValidateSession(ctx, session.AccessToken)
	if err != nil {
		return newCommandError("validate login session", classifyExitCode(err), err)
	}
	session.Identity = identity

	nodeIdentity, err := enroll.LoadIdentity(ctx, deps.CredentialStore)
	if err != nil {
		return newCommandError("load enrolled node identity", ExitCodePreflight, err)
	}
	if nodeIdentity.OrgID == "" || nodeIdentity.NetworkID == "" {
		return newCommandError("enrolled node identity is incomplete; rerun enroll", ExitCodePreflight, nil)
	}

	if runtimeDeps, ok := deps.ClientRuntime.(*runtimepkg.ClientRuntime); ok {
		if controlPlane, ok := runtimeDeps.ControlPlane.(*runtimepkg.BackendControlPlane); ok {
			controlPlane.SetScope(controlbackend.SubscriptionScope{
				OrgID:     nodeIdentity.OrgID,
				NetworkID: nodeIdentity.NetworkID,
				NodeID:    nodeIdentity.NodeID,
			})
		}
	}

	backendHealth, err := probeBackend(ctx, deps)
	if err != nil {
		return newCommandError("control backend preflight failed", ExitCodePreflight, err)
	}

	if *dryRun {
		_, _ = fmt.Fprintf(stdout, "Client runtime dry-run successful for subject=%s backendHealthy=%t\n", session.Identity.Subject, backendHealth.Healthy)
		return nil
	}

	_, _ = fmt.Fprintf(stdout, "Client runtime starting for subject=%s\n", session.Identity.Subject)
	return deps.ClientRuntime.Run(ctx, session)
}

func probeBackend(ctx context.Context, deps Deps) (controlbackend.HealthStatus, error) {
	if deps.ControlBackend == nil {
		return controlbackend.HealthStatus{}, fmt.Errorf("control backend is not configured")
	}

	probeToken := deps.BackendConfig.ControlToken
	status, err := controlbackend.ProbeHealth(ctx, deps.ControlBackend, probeToken)
	if err != nil {
		return status, err
	}

	return status, nil
}
