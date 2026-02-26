package cmd

import (
	"context"
	"flag"
	"fmt"
	"io"

	"github.com/remcode/l4-tunnel/apps/agent-cli/internal/enroll"
)

func runServerHandler(ctx context.Context, args []string, stdout, stderr io.Writer, deps Deps) error {
	if deps.CredentialStore == nil {
		return fmt.Errorf("credential storage is not configured")
	}
	if deps.ServerRuntime == nil {
		return fmt.Errorf("server runtime is not configured")
	}

	fs := flag.NewFlagSet("run-server", flag.ContinueOnError)
	fs.SetOutput(stderr)
	dryRun := fs.Bool("dry-run", false, "Validate startup prerequisites and exit")
	if err := fs.Parse(args); err != nil {
		return errUsage
	}

	identity, err := enroll.LoadIdentity(ctx, deps.CredentialStore)
	if err != nil {
		return fmt.Errorf("load enrolled node identity: %w", err)
	}

	if *dryRun {
		_, _ = fmt.Fprintf(stdout, "Server runtime dry-run successful for node=%s\n", identity.NodeID)
		return nil
	}

	_, _ = fmt.Fprintf(stdout, "Server runtime starting for node=%s\n", identity.NodeID)
	return deps.ServerRuntime.Run(ctx, identity)
}
