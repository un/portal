package cmd

import (
	"context"
	"flag"
	"fmt"
	"io"

	"github.com/remcode/l4-tunnel/apps/agent-cli/internal/auth"
)

func runClientHandler(ctx context.Context, args []string, stdout, stderr io.Writer, deps Deps) error {
	if deps.CredentialStore == nil {
		return fmt.Errorf("credential storage is not configured")
	}
	if deps.ClientRuntime == nil {
		return fmt.Errorf("client runtime is not configured")
	}

	fs := flag.NewFlagSet("run-client", flag.ContinueOnError)
	fs.SetOutput(stderr)
	dryRun := fs.Bool("dry-run", false, "Validate startup prerequisites and exit")
	if err := fs.Parse(args); err != nil {
		return errUsage
	}

	session, err := auth.LoadSession(ctx, deps.CredentialStore)
	if err != nil {
		return fmt.Errorf("load login session: %w", err)
	}

	if *dryRun {
		_, _ = fmt.Fprintf(stdout, "Client runtime dry-run successful for subject=%s\n", session.Identity.Subject)
		return nil
	}

	_, _ = fmt.Fprintf(stdout, "Client runtime starting for subject=%s\n", session.Identity.Subject)
	return deps.ClientRuntime.Run(ctx, session)
}
