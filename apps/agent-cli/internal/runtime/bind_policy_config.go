package runtime

import (
	"fmt"
	"strconv"
	"strings"
)

type BindPolicyConfig struct {
	Policy          PortConflictPolicy
	RemapStart      uint16
	RemapFinish     uint16
	ConfiguredRemap bool
}

func LoadBindPolicyConfigFromEnv(lookup func(string) (string, bool)) (BindPolicyConfig, error) {
	if lookup == nil {
		lookup = func(string) (string, bool) { return "", false }
	}

	config := BindPolicyConfig{Policy: PortConflictPolicyFail}
	if value, ok := lookup("AGENT_BIND_CONFLICT_POLICY"); ok {
		switch policy := PortConflictPolicy(strings.ToLower(strings.TrimSpace(value))); policy {
		case PortConflictPolicyFail, PortConflictPolicySkip, PortConflictPolicyRemap:
			config.Policy = policy
		default:
			return BindPolicyConfig{}, fmt.Errorf("AGENT_BIND_CONFLICT_POLICY must be one of fail|skip|remap")
		}
	}

	startRaw, hasStart := lookup("AGENT_BIND_REMAP_START")
	finishRaw, hasFinish := lookup("AGENT_BIND_REMAP_FINISH")
	if !hasStart && !hasFinish {
		return config, nil
	}
	if !hasStart || !hasFinish {
		return BindPolicyConfig{}, fmt.Errorf("AGENT_BIND_REMAP_START and AGENT_BIND_REMAP_FINISH must both be set")
	}

	start, err := parseRemapPort(startRaw)
	if err != nil {
		return BindPolicyConfig{}, fmt.Errorf("AGENT_BIND_REMAP_START: %w", err)
	}
	finish, err := parseRemapPort(finishRaw)
	if err != nil {
		return BindPolicyConfig{}, fmt.Errorf("AGENT_BIND_REMAP_FINISH: %w", err)
	}
	if finish < start {
		return BindPolicyConfig{}, fmt.Errorf("AGENT_BIND_REMAP_FINISH must be greater than or equal to AGENT_BIND_REMAP_START")
	}

	config.RemapStart = start
	config.RemapFinish = finish
	config.ConfiguredRemap = true
	return config, nil
}

func ApplyBindPolicyConfig(manager *LocalBindManager, config BindPolicyConfig) {
	if manager == nil {
		return
	}
	manager.ConflictPolicy = config.Policy
	if config.ConfiguredRemap {
		manager.RemapRangeStart = config.RemapStart
		manager.RemapRangeFinish = config.RemapFinish
	}
}

func parseRemapPort(value string) (uint16, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return 0, fmt.Errorf("must not be empty")
	}
	parsed, err := strconv.ParseUint(value, 10, 16)
	if err != nil {
		return 0, fmt.Errorf("must be a valid port")
	}
	if parsed == 0 {
		return 0, fmt.Errorf("must be greater than zero")
	}
	return uint16(parsed), nil
}
