package cli

import (
	"errors"
	"fmt"
	"io"
	"os"

	"github.com/un/portal/apps/portalmap/internal/config"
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
		fmt.Fprintln(stdout, "portalmap status scaffold ready")
		return 0
	case CommandDoctor:
		fmt.Fprintln(stdout, "portalmap doctor scaffold ready")
		return 0
	case CommandNav:
		fmt.Fprintln(stdout, "portalmap nav scaffold ready")
		return 0
	case CommandGC:
		fmt.Fprintln(stdout, "portalmap gc scaffold ready")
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
