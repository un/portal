package cli

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"

	"github.com/un/portal/apps/portalmap/internal/config"
	"github.com/un/portal/apps/portalmap/internal/state"
)

func Run(args []string, stdout io.Writer, stderr io.Writer) int {
	invocation, err := ParseArgs(args)
	if err != nil {
		WriteError(stderr, err)
		printHelp(stderr)
		return 2
	}

	switch invocation.Command {
	case CommandHelp:
		printHelp(stdout)
		return 0
	case CommandRun:
		cwd, err := os.Getwd()
		if err != nil {
			WriteError(stderr, NewCodedError(CodeUsage, "failed to resolve working directory", err))
			return 1
		}

		resolution, err := config.ResolveSuffix(cwd, invocation.Run.SuffixFlag)
		if err != nil {
			switch {
			case errors.Is(err, config.ErrSuffixUnresolved):
				WriteError(stderr, NewCodedError(CodeSuffixUnresolved, "suffix is required via --suffix, package.json, or portalmap.config.json", err))
			case errors.Is(err, config.ErrConfigNotFound):
				WriteError(stderr, NewCodedError(CodeConfigNotFound, "portalmap.config.json was not found at repository root", err))
			default:
				WriteError(stderr, NewCodedError(CodeUsage, "failed to resolve suffix", err))
			}
			return 1
		}

		fmt.Fprintf(stdout, "portalmap run scaffold ready (suffix=%02d source=%s child=%v)\n", resolution.Suffix, resolution.Source, invocation.Run.Child)
		return 0
	case CommandStatus:
		paths, err := state.ResolvePaths(invocation.Options.StateFile)
		if err != nil {
			WriteError(stderr, NewCodedError(CodeUsage, "failed to resolve state file paths", err))
			return 1
		}
		store := state.NewStore(paths)
		snapshot, err := store.ReadSnapshot()
		if err != nil {
			if state.ErrorCode(err) == state.CodeStateCorrupt {
				WriteError(stderr, NewCodedError(CodeStateCorrupt, "state file is corrupt", err))
				return 1
			}
			WriteError(stderr, NewCodedError(CodeUsage, "failed to read state snapshot", err))
			return 1
		}

		if invocation.Options.JSON {
			payload := map[string]any{
				"schema_version": state.SchemaVersionV1,
				"state_file":     paths.StateFile,
				"snapshot":       snapshot,
			}
			encoded, err := json.MarshalIndent(payload, "", "  ")
			if err != nil {
				WriteError(stderr, NewCodedError(CodeUsage, "failed to marshal status json", err))
				return 1
			}
			fmt.Fprintln(stdout, string(encoded))
			return 0
		}

		fmt.Fprintf(stdout, "portalmap status: repos=%d state_file=%s\n", len(snapshot.Repos), paths.StateFile)
		return 0
	case CommandDoctor:
		fmt.Fprintln(stdout, "portalmap doctor scaffold ready")
		return 0
	case CommandNav:
		fmt.Fprintln(stdout, "portalmap nav scaffold ready")
		return 0
	case CommandGC:
		paths, err := state.ResolvePaths(invocation.Options.StateFile)
		if err != nil {
			WriteError(stderr, NewCodedError(CodeUsage, "failed to resolve state file paths", err))
			return 1
		}
		store := state.NewStore(paths)
		repairOpts := state.RepairOptions{}
		if invocation.GC != nil {
			repairOpts.Restore = invocation.GC.Repair
			repairOpts.DryRun = invocation.GC.DryRun
		}
		report, err := store.Repair(repairOpts)
		if err != nil {
			switch state.ErrorCode(err) {
			case state.CodeStateCorrupt:
				WriteError(stderr, NewCodedError(CodeStateCorrupt, "state repair failed", err))
			case state.CodeStateLockTimeout:
				WriteError(stderr, NewCodedError(CodeStateLockTimeout, "timed out acquiring state lock", err))
			default:
				WriteError(stderr, NewCodedError(CodeUsage, "gc failed", err))
			}
			return 1
		}

		if invocation.Options.JSON {
			encoded, err := json.MarshalIndent(report, "", "  ")
			if err != nil {
				WriteError(stderr, NewCodedError(CodeUsage, "failed to marshal gc json", err))
				return 1
			}
			fmt.Fprintln(stdout, string(encoded))
			return 0
		}
		fmt.Fprintf(stdout, "portalmap gc: %s\n", report.Message)
		return 0
	default:
		WriteError(stderr, NewCodedError(CodeUsage, "unknown command", nil))
		printHelp(stderr)
		return 2
	}
}

func printHelp(w io.Writer) {
	fmt.Fprintln(w, "portalmap")
	fmt.Fprintln(w, "")
	fmt.Fprintln(w, "Usage:")
	fmt.Fprintln(w, "  portalmap -s 00 -- <command ...>")
	fmt.Fprintln(w, "  portalmap --suffix 00 -- <command ...>")
	fmt.Fprintln(w, "  portalmap status")
	fmt.Fprintln(w, "  portalmap doctor")
	fmt.Fprintln(w, "  portalmap nav")
	fmt.Fprintln(w, "  portalmap gc")
}
