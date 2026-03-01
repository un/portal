package cmd

import (
	"strings"
	"testing"
)

func TestRedactSensitiveTextMasksBearerAndQueryTokens(t *testing.T) {
	input := "Authorization: Bearer token_live_123 access_token=at_live_456 refresh_token=rt_live_789"
	masked := redactSensitiveText(input)

	if masked == input {
		t.Fatalf("expected redaction to change input")
	}
	if containsAny(masked, "token_live_123", "at_live_456", "rt_live_789") {
		t.Fatalf("expected sensitive values to be redacted, got %q", masked)
	}
}

func TestRedactSensitiveTextMasksExplicitSecrets(t *testing.T) {
	masked := redactSensitiveText("probe failed: control token secret-control", "secret-control")
	if containsAny(masked, "secret-control") {
		t.Fatalf("expected explicit secret redaction, got %q", masked)
	}
}

func containsAny(value string, secrets ...string) bool {
	for _, secret := range secrets {
		if secret != "" && strings.Contains(value, secret) {
			return true
		}
	}
	return false
}
