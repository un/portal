package cmd

import (
	"context"
	"flag"
	"fmt"
	"io"

	"github.com/un/portal/apps/agent-cli/internal/enroll"
)

func runServerHandler(ctx context.Context, args []string, stdout, stderr io.Writer, deps Deps) error {
	if deps.InitError != nil {
		return newCommandError("initialize dependencies", ExitCodePreflight, deps.InitError)
	}
	if deps.CredentialStore == nil {
		return newCommandError("credential storage is not configured", ExitCodePreflight, nil)
	}
	if deps.ServerRuntime == nil {
		return newCommandError("server runtime is not configured", ExitCodePreflight, nil)
	}

	fs := flag.NewFlagSet("run-server", flag.ContinueOnError)
	fs.SetOutput(stderr)
	dryRun := fs.Bool("dry-run", false, "Validate startup prerequisites and exit")
	if err := fs.Parse(args); err != nil {
		return errUsage
	}

	identity, err := enroll.LoadIdentity(ctx, deps.CredentialStore)
	if err != nil {
		return newCommandError("load enrolled node identity", ExitCodeAuth, err)
	}

	if identity.NodeID == "" || identity.OrgID == "" || identity.NetworkID == "" {
		return newCommandError("node identity is incomplete; rerun enroll", ExitCodePreflight, nil)
	}

	backendHealth, err := probeBackend(ctx, deps)
	if err != nil {
		return newCommandError("control backend preflight failed", ExitCodePreflight, err)
	}

	if *dryRun {
		_, _ = fmt.Fprintf(stdout, "Server runtime dry-run successful for node=%s backendHealthy=%t\n", identity.NodeID, backendHealth.Healthy)
		return nil
	}

	_, _ = fmt.Fprintf(stdout, "Server runtime starting for node=%s\n", identity.NodeID)
	return deps.ServerRuntime.Run(ctx, identity)
}
