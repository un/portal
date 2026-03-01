package runtime

import (
	"context"
	"fmt"
	"strconv"
	"strings"
)

type ConfiguredPortScanner struct {
	Ports []uint16
}

func (s *ConfiguredPortScanner) ListOpenPorts(_ context.Context) ([]uint16, error) {
	return normalizePorts(s.Ports), nil
}

func ParsePortList(value string) ([]uint16, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return []uint16{}, nil
	}

	parts := strings.Split(value, ",")
	ports := make([]uint16, 0, len(parts))
	for _, part := range parts {
		trimmed := strings.TrimSpace(part)
		if trimmed == "" {
			continue
		}
		parsed, err := strconv.ParseUint(trimmed, 10, 16)
		if err != nil || parsed == 0 {
			return nil, fmt.Errorf("invalid port %q", trimmed)
		}
		ports = append(ports, uint16(parsed))
	}

	return normalizePorts(ports), nil
}
