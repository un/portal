package cli

import (
	"reflect"
	"testing"
)

func TestParseArgsRunWithShortSuffixFlag(t *testing.T) {
	invocation, err := ParseArgs([]string{"-s", "00", "--", "next", "dev"})
	if err != nil {
		t.Fatalf("parse: %v", err)
	}

	if invocation.Command != CommandRun {
		t.Fatalf("expected run command, got %q", invocation.Command)
	}
	if invocation.Run == nil {
		t.Fatal("expected run payload")
	}
	if invocation.Run.SuffixFlag == nil || *invocation.Run.SuffixFlag != "00" {
		t.Fatalf("expected suffix flag 00, got %#v", invocation.Run.SuffixFlag)
	}

	expectedChild := []string{"next", "dev"}
	if !reflect.DeepEqual(invocation.Run.Child, expectedChild) {
		t.Fatalf("expected child %v, got %v", expectedChild, invocation.Run.Child)
	}
}

func TestParseArgsRunWithLongSuffixFlag(t *testing.T) {
	invocation, err := ParseArgs([]string{"--suffix", "99", "--", "npm", "run", "dev"})
	if err != nil {
		t.Fatalf("parse: %v", err)
	}

	if invocation.Command != CommandRun {
		t.Fatalf("expected run command, got %q", invocation.Command)
	}
	if invocation.Run == nil {
		t.Fatal("expected run payload")
	}
	if invocation.Run.SuffixFlag == nil || *invocation.Run.SuffixFlag != "99" {
		t.Fatalf("expected suffix flag 99, got %#v", invocation.Run.SuffixFlag)
	}
}

func TestParseArgsSubcommands(t *testing.T) {
	tests := []struct {
		name     string
		args     []string
		expected CommandKind
	}{
		{name: "status", args: []string{"status"}, expected: CommandStatus},
		{name: "doctor", args: []string{"doctor"}, expected: CommandDoctor},
		{name: "nav", args: []string{"nav"}, expected: CommandNav},
		{name: "gc", args: []string{"gc"}, expected: CommandGC},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			invocation, err := ParseArgs(tc.args)
			if err != nil {
				t.Fatalf("parse: %v", err)
			}
			if invocation.Command != tc.expected {
				t.Fatalf("expected %q, got %q", tc.expected, invocation.Command)
			}
		})
	}
}

func TestParseArgsStatusWithJSONAndStateFile(t *testing.T) {
	invocation, err := ParseArgs([]string{"status", "--json", "--state-file", "/tmp/custom-state.json"})
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if invocation.Command != CommandStatus {
		t.Fatalf("expected status command, got %q", invocation.Command)
	}
	if !invocation.Options.JSON {
		t.Fatal("expected --json to be set")
	}
	if invocation.Options.StateFile != "/tmp/custom-state.json" {
		t.Fatalf("unexpected state file override %q", invocation.Options.StateFile)
	}
}

func TestParseArgsGCRepairFlags(t *testing.T) {
	invocation, err := ParseArgs([]string{"gc", "--repair", "--dry-run", "--json"})
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if invocation.Command != CommandGC {
		t.Fatalf("expected gc command, got %q", invocation.Command)
	}
	if invocation.GC == nil || !invocation.GC.Repair || !invocation.GC.DryRun {
		t.Fatalf("unexpected gc invocation payload: %#v", invocation.GC)
	}
	if !invocation.Options.JSON {
		t.Fatal("expected json option for gc command")
	}
}

func TestParseArgsHelp(t *testing.T) {
	invocation, err := ParseArgs([]string{"--help"})
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if invocation.Command != CommandHelp {
		t.Fatalf("expected help, got %q", invocation.Command)
	}
}

func TestParseArgsRunMissingSeparatorFails(t *testing.T) {
	_, err := ParseArgs([]string{"-s", "00", "next", "dev"})
	if err == nil {
		t.Fatal("expected parse error")
	}
}
