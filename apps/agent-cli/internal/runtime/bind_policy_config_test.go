package runtime

import "testing"

func TestLoadBindPolicyConfigFromEnvParsesPolicyAndRange(t *testing.T) {
	lookup := func(key string) (string, bool) {
		switch key {
		case "AGENT_BIND_CONFLICT_POLICY":
			return "remap", true
		case "AGENT_BIND_REMAP_START":
			return "4100", true
		case "AGENT_BIND_REMAP_FINISH":
			return "4200", true
		default:
			return "", false
		}
	}

	config, err := LoadBindPolicyConfigFromEnv(lookup)
	if err != nil {
		t.Fatalf("load bind policy config failed: %v", err)
	}
	if config.Policy != PortConflictPolicyRemap {
		t.Fatalf("expected remap policy, got %s", config.Policy)
	}
	if config.RemapStart != 4100 || config.RemapFinish != 4200 {
		t.Fatalf("unexpected remap range: %+v", config)
	}
}

func TestLoadBindPolicyConfigFromEnvRejectsPartialRange(t *testing.T) {
	lookup := func(key string) (string, bool) {
		if key == "AGENT_BIND_REMAP_START" {
			return "4100", true
		}
		return "", false
	}

	if _, err := LoadBindPolicyConfigFromEnv(lookup); err == nil {
		t.Fatalf("expected error for partial remap range config")
	}
}
