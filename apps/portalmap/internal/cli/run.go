package cli

import (
	"fmt"
	"io"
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
		fmt.Fprintf(stdout, "portalmap run scaffold ready (child=%v)\n", invocation.Run.Child)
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
