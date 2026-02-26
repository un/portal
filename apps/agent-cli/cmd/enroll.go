package cmd

import (
	"context"
	"flag"
	"fmt"
	"io"
	"strings"

	"github.com/remcode/l4-tunnel/apps/agent-cli/internal/enroll"
)

func enrollHandler(ctx context.Context, args []string, stdout, stderr io.Writer, deps Deps) error {
	if deps.CredentialStore == nil {
		return fmt.Errorf("credential storage is not configured")
	}
	if deps.EnrollProvider == nil {
		return fmt.Errorf("enroll provider is not configured")
	}

	fs := flag.NewFlagSet("enroll", flag.ContinueOnError)
	fs.SetOutput(stderr)
	bootstrapToken := fs.String("bootstrap-token", "", "One-time bootstrap token")
	if err := fs.Parse(args); err != nil {
		return errUsage
	}
	if strings.TrimSpace(*bootstrapToken) == "" {
		_, _ = io.WriteString(stderr, "Usage: agent enroll --bootstrap-token <token>\n")
		return errUsage
	}

	identity, err := deps.EnrollProvider.ExchangeBootstrap(ctx, *bootstrapToken)
	if err != nil {
		return fmt.Errorf("exchange bootstrap token: %w", err)
	}

	if err := enroll.SaveIdentity(ctx, deps.CredentialStore, identity); err != nil {
		return fmt.Errorf("persist node identity: %w", err)
	}

	_, _ = fmt.Fprintf(stdout, "Enrollment successful for node=%s org=%s network=%s\n", identity.NodeID, identity.OrgID, identity.NetworkID)
	return nil
}
