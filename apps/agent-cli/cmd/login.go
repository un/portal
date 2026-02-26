package cmd

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"strings"

	"github.com/remcode/l4-tunnel/apps/agent-cli/internal/auth"
	controlbackend "github.com/remcode/l4-tunnel/packages/control-backend"
)

func loginHandler(ctx context.Context, args []string, stdout, stderr io.Writer, deps Deps) error {
	if deps.CredentialStore == nil {
		return fmt.Errorf("credential storage is not configured")
	}
	if deps.AuthProvider == nil {
		return fmt.Errorf("auth provider is not configured")
	}

	fs := flag.NewFlagSet("login", flag.ContinueOnError)
	fs.SetOutput(stderr)
	authCode := fs.String("auth-code", "", "Authorization code from web login callback")
	if err := fs.Parse(args); err != nil {
		return errUsage
	}
	if strings.TrimSpace(*authCode) == "" {
		_, _ = io.WriteString(stderr, "Usage: agent login --auth-code <code>\n")
		return errUsage
	}

	start, err := deps.AuthProvider.StartLogin(ctx)
	if err != nil {
		return fmt.Errorf("start login: %w", err)
	}
	_, _ = fmt.Fprintf(stdout, "Open in browser: %s\n", start.LoginURL)

	token, err := deps.AuthProvider.ExchangeCode(ctx, start.State, *authCode)
	if err != nil {
		return fmt.Errorf("exchange auth code: %w", err)
	}

	identity, err := deps.AuthProvider.ValidateSession(ctx, token.AccessToken)
	if err != nil {
		var backendErr *controlbackend.BackendError
		if errors.As(err, &backendErr) && backendErr.Code == controlbackend.ErrorAuthExpiredToken {
			refreshed, refreshErr := deps.AuthProvider.Refresh(ctx, token.RefreshToken)
			if refreshErr != nil {
				return fmt.Errorf("refresh token: %w", refreshErr)
			}
			token = refreshed
			identity, err = deps.AuthProvider.ValidateSession(ctx, token.AccessToken)
		}
	}
	if err != nil {
		return fmt.Errorf("validate session: %w", err)
	}

	if err := auth.SaveSession(ctx, deps.CredentialStore, auth.Session{
		AccessToken:  token.AccessToken,
		RefreshToken: token.RefreshToken,
		Identity:     identity,
	}); err != nil {
		return fmt.Errorf("persist session: %w", err)
	}

	_, _ = fmt.Fprintf(stdout, "Login successful for %s (org=%s)\n", identity.Subject, identity.OrgID)
	return nil
}
