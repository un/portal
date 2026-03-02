package envmap

import (
	"fmt"
	"sort"
	"strings"
	"unicode"
)

type CollisionError struct {
	Token    string
	Packages []string
}

func (e *CollisionError) Error() string {
	return fmt.Sprintf("normalized env token %q collides for packages %v", e.Token, e.Packages)
}

func NormalizePackageName(packageName string) (string, error) {
	trimmed := strings.TrimSpace(packageName)
	if trimmed == "" {
		return "", fmt.Errorf("package name is empty")
	}

	var b strings.Builder
	lastUnderscore := false

	for _, r := range strings.ToUpper(trimmed) {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			b.WriteRune(r)
			lastUnderscore = false
			continue
		}

		if !lastUnderscore {
			b.WriteByte('_')
			lastUnderscore = true
		}
	}

	normalized := strings.Trim(b.String(), "_")
	if normalized == "" {
		return "", fmt.Errorf("package name %q normalized to empty token", packageName)
	}

	return normalized, nil
}

func BuildNormalizedMap(packageNames []string) (map[string]string, error) {
	result := make(map[string]string, len(packageNames))
	byToken := make(map[string][]string, len(packageNames))

	for _, name := range packageNames {
		token, err := NormalizePackageName(name)
		if err != nil {
			return nil, err
		}
		result[name] = token
		byToken[token] = append(byToken[token], name)
	}

	for token, names := range byToken {
		if len(names) < 2 {
			continue
		}
		sort.Strings(names)
		return nil, &CollisionError{Token: token, Packages: names}
	}

	return result, nil
}
