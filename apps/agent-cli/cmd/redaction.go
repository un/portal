package cmd

import (
	"regexp"
	"strings"
)

var (
	bearerTokenPattern = regexp.MustCompile(`(?i)\bBearer\s+[A-Za-z0-9._~+\-/=]+`)
	jsonTokenPattern   = regexp.MustCompile(`(?i)"(access_token|refresh_token|bootstrap_token|control_token|token|authorization)"\s*:\s*"[^"]*"`)
	queryTokenPattern  = regexp.MustCompile(`(?i)\b(access_token|refresh_token|bootstrap_token|control_token|token|authorization)=([^&\s]+)`)
)

func redactSensitiveText(value string, secrets ...string) string {
	value = strings.TrimSpace(value)
	if value == "" {
		return ""
	}

	redacted := value
	for _, secret := range secrets {
		secret = strings.TrimSpace(secret)
		if secret == "" {
			continue
		}
		redacted = strings.ReplaceAll(redacted, secret, "<redacted>")
	}

	redacted = bearerTokenPattern.ReplaceAllString(redacted, "Bearer <redacted>")
	redacted = jsonTokenPattern.ReplaceAllStringFunc(redacted, func(segment string) string {
		idx := strings.Index(segment, ":")
		if idx < 0 {
			return segment
		}
		return segment[:idx+1] + " \"<redacted>\""
	})
	redacted = queryTokenPattern.ReplaceAllString(redacted, "$1=<redacted>")

	return redacted
}
