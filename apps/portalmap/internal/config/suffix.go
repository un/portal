package config

import (
	"fmt"
	"strconv"
	"strings"
)

func ParseSuffix(raw string) (int, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return 0, fmt.Errorf("suffix is empty")
	}

	v, err := strconv.Atoi(trimmed)
	if err != nil {
		return 0, fmt.Errorf("suffix must be an integer in range 0..99: %w", err)
	}

	if err := ValidateSuffix(v); err != nil {
		return 0, err
	}

	return v, nil
}

func ValidateSuffix(v int) error {
	if v < 0 || v > 99 {
		return fmt.Errorf("suffix %d out of range 0..99", v)
	}
	return nil
}
