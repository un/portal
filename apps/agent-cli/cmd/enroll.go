package cmd

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"strings"

	"github.com/un/portal/apps/agent-cli/internal/credentials"
	"github.com/un/portal/apps/agent-cli/internal/enroll"
	controlbackend "github.com/un/portal/packages/control-backend"
)

func enrollHandler(ctx context.Context, args []string, stdout, stderr io.Writer, deps Deps) error {
	if deps.InitError != nil {
		return newCommandError("initialize dependencies", ExitCodePreflight, deps.InitError)
	}
	if deps.CredentialStore == nil {
		return newCommandError("credential storage is not configured", ExitCodePreflight, nil)
	}
	if deps.EnrollProvider == nil {
		return newCommandError("enroll provider is not configured", ExitCodePreflight, nil)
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

	currentIdentity, loadErr := enroll.LoadIdentity(ctx, deps.CredentialStore)
	hasIdentity := loadErr == nil
	if loadErr != nil && !errors.Is(loadErr, credentials.ErrNotFound) {
		return fmt.Errorf("load existing node identity: %w", loadErr)
	}

	incomingIdentity, err := deps.EnrollProvider.ExchangeBootstrap(ctx, *bootstrapToken)
	if err != nil {
		return fmt.Errorf("exchange bootstrap token: %w", err)
	}

	if hasIdentity {
		if identitiesEqual(currentIdentity, incomingIdentity) {
			_, _ = fmt.Fprintf(stdout, "Node already enrolled: node=%s org=%s network=%s\n", currentIdentity.NodeID, currentIdentity.OrgID, currentIdentity.NetworkID)
			return nil
		}
		return controlbackend.NewBackendError(
			"enrollment.exchange",
			controlbackend.ErrorConflict,
			fmt.Sprintf("existing identity conflict: local node=%s incoming node=%s", currentIdentity.NodeID, incomingIdentity.NodeID),
			nil,
		)
	}

	if err := enroll.SaveIdentity(ctx, deps.CredentialStore, incomingIdentity); err != nil {
		return fmt.Errorf("persist node identity: %w", err)
	}

	_, _ = fmt.Fprintf(stdout, "Enrollment successful for node=%s org=%s network=%s\n", incomingIdentity.NodeID, incomingIdentity.OrgID, incomingIdentity.NetworkID)
	return nil
}

func identitiesEqual(a, b enroll.NodeIdentity) bool {
	return strings.EqualFold(strings.TrimSpace(a.NodeID), strings.TrimSpace(b.NodeID)) &&
		strings.EqualFold(strings.TrimSpace(a.OrgID), strings.TrimSpace(b.OrgID)) &&
		strings.EqualFold(strings.TrimSpace(a.NetworkID), strings.TrimSpace(b.NetworkID))
}
