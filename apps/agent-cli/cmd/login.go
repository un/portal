package cmd

import (
	"context"
	"flag"
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/un/portal/apps/agent-cli/internal/auth"
)

func loginHandler(ctx context.Context, args []string, stdout, stderr io.Writer, deps Deps) error {
	if deps.InitError != nil {
		return newCommandError("initialize dependencies", ExitCodePreflight, deps.InitError)
	}
	if deps.CredentialStore == nil {
		return newCommandError("credential storage is not configured", ExitCodePreflight, nil)
	}
	if deps.AuthProvider == nil {
		return newCommandError("auth provider is not configured", ExitCodePreflight, nil)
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
	if !start.Expires.IsZero() {
		_, _ = fmt.Fprintf(stdout, "Open in browser before %s: %s\n", start.Expires.UTC().Format(time.RFC3339), start.LoginURL)
	} else {
		_, _ = fmt.Fprintf(stdout, "Open in browser: %s\n", start.LoginURL)
	}

	tokens, err := deps.AuthProvider.ExchangeCode(ctx, start.State, *authCode)
	if err != nil {
		return fmt.Errorf("exchange auth code: %w", err)
	}

	identity, err := deps.AuthProvider.ValidateSession(ctx, tokens.AccessToken)
	if err != nil {
		return fmt.Errorf("validate session: %w", err)
	}

	session := auth.Session{
		AccessToken:      tokens.AccessToken,
		RefreshToken:     tokens.RefreshToken,
		Identity:         identity,
		IssuedAt:         tokens.IssuedAt,
		AccessExpiresAt:  tokens.AccessExpiresAt,
		RefreshExpiresAt: tokens.RefreshExpiresAt,
	}
	if session.IssuedAt.IsZero() {
		session.IssuedAt = time.Now().UTC()
	}
	if err := auth.SaveSession(ctx, deps.CredentialStore, session); err != nil {
		return fmt.Errorf("persist session: %w", err)
	}

	_, _ = fmt.Fprintf(stdout, "Login successful for %s (org=%s)\n", identity.Subject, identity.OrgID)
	return nil
}
