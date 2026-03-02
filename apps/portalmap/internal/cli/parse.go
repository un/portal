package cli

import (
	"fmt"
	"strings"
)

func ParseArgs(args []string) (Invocation, error) {
	if len(args) == 0 {
		return Invocation{Command: CommandHelp}, nil
	}

	first := args[0]
	switch first {
	case "help", "-h", "--help":
		return Invocation{Command: CommandHelp}, nil
	case "status":
		return parseStatusArgs(args[1:])
	case "doctor":
		return parseSingleton(CommandDoctor, args[1:])
	case "nav":
		return parseNavArgs(args[1:])
	case "gc":
		return parseGCArgs(args[1:])
	case "run":
		return parseRunArgs(args[1:])
	default:
		return parseRunArgs(args)
	}
}

func parseSingleton(command CommandKind, args []string) (Invocation, error) {
	options, err := parseCommonOptions(args)
	if err != nil {
		return Invocation{}, err
	}
	return Invocation{Command: command, Options: options}, nil
}

func parseRunArgs(args []string) (Invocation, error) {
	var suffixFlag *string
	options := CommonOptions{}
	run := &RunInvocation{}
	separator := -1

	for i := 0; i < len(args); i++ {
		token := args[i]

		if token == "--" {
			separator = i
			break
		}

		switch {
		case token == "-s" || token == "--suffix":
			if i+1 >= len(args) {
				return Invocation{}, NewCodedError(CodeUsage, "suffix flag requires a value", nil)
			}
			value := args[i+1]
			if suffixFlag != nil && *suffixFlag != value {
				return Invocation{}, NewCodedError(CodeUsage, "multiple conflicting suffix flags were provided", nil)
			}
			suffixFlag = &value
			i++
		case strings.HasPrefix(token, "--suffix="):
			value := strings.TrimPrefix(token, "--suffix=")
			if suffixFlag != nil && *suffixFlag != value {
				return Invocation{}, NewCodedError(CodeUsage, "multiple conflicting suffix flags were provided", nil)
			}
			suffixFlag = &value
		case token == "--json":
			options.JSON = true
		case token == "--verbose":
			options.Verbose = true
		case token == "--repo-root":
			if i+1 >= len(args) {
				return Invocation{}, NewCodedError(CodeUsage, "--repo-root requires a value", nil)
			}
			run.RepoRoot = args[i+1]
			i++
		case strings.HasPrefix(token, "--repo-root="):
			run.RepoRoot = strings.TrimPrefix(token, "--repo-root=")
		case token == "--no-retry":
			run.NoRetry = true
		case token == "--state-file":
			if i+1 >= len(args) {
				return Invocation{}, NewCodedError(CodeUsage, "--state-file requires a value", nil)
			}
			options.StateFile = args[i+1]
			i++
		case strings.HasPrefix(token, "--state-file="):
			options.StateFile = strings.TrimPrefix(token, "--state-file=")
		case strings.HasPrefix(token, "-"):
			return Invocation{}, NewCodedError(CodeUsage, fmt.Sprintf("unknown flag %q", token), nil)
		default:
			return Invocation{}, NewCodedError(CodeUsage, "run command requires -- separator before child command", nil)
		}
	}

	if separator < 0 {
		return Invocation{}, NewCodedError(CodeUsage, "run command requires -- separator before child command", nil)
	}

	child := args[separator+1:]
	if len(child) == 0 {
		return Invocation{}, NewCodedError(CodeUsage, "missing child command after --", nil)
	}
	run.SuffixFlag = suffixFlag
	run.Child = child

	return Invocation{
		Command: CommandRun,
		Options: options,
		Run:     run,
	}, nil
}

func parseStatusArgs(args []string) (Invocation, error) {
	options, err := parseCommonOptions(args)
	if err != nil {
		return Invocation{}, err
	}
	return Invocation{
		Command: CommandStatus,
		Options: options,
		Status:  &StatusInvocation{},
	}, nil
}

func parseNavArgs(args []string) (Invocation, error) {
	options := CommonOptions{}
	nav := &NavInvocation{}

	for i := 0; i < len(args); i++ {
		token := args[i]
		switch {
		case token == "--json":
			options.JSON = true
		case token == "--verbose":
			options.Verbose = true
		case token == "--state-file":
			if i+1 >= len(args) {
				return Invocation{}, NewCodedError(CodeUsage, "--state-file requires a value", nil)
			}
			options.StateFile = args[i+1]
			i++
		case strings.HasPrefix(token, "--state-file="):
			options.StateFile = strings.TrimPrefix(token, "--state-file=")
		case token == "--scan-interval":
			if i+1 >= len(args) {
				return Invocation{}, NewCodedError(CodeUsage, "--scan-interval requires a value", nil)
			}
			nav.ScanInterval = args[i+1]
			i++
		case strings.HasPrefix(token, "--scan-interval="):
			nav.ScanInterval = strings.TrimPrefix(token, "--scan-interval=")
		default:
			return Invocation{}, NewCodedError(CodeUsage, fmt.Sprintf("unknown flag %q", token), nil)
		}
	}

	return Invocation{
		Command: CommandNav,
		Options: options,
		Nav:     nav,
	}, nil
}

func parseGCArgs(args []string) (Invocation, error) {
	options := CommonOptions{}
	gc := &GCInvocation{}

	for i := 0; i < len(args); i++ {
		token := args[i]
		switch {
		case token == "--json":
			options.JSON = true
		case token == "--verbose":
			options.Verbose = true
		case token == "--repair":
			gc.Repair = true
		case token == "--dry-run":
			gc.DryRun = true
		case token == "--state-file":
			if i+1 >= len(args) {
				return Invocation{}, NewCodedError(CodeUsage, "--state-file requires a value", nil)
			}
			options.StateFile = args[i+1]
			i++
		case strings.HasPrefix(token, "--state-file="):
			options.StateFile = strings.TrimPrefix(token, "--state-file=")
		default:
			return Invocation{}, NewCodedError(CodeUsage, fmt.Sprintf("unknown flag %q", token), nil)
		}
	}

	return Invocation{
		Command: CommandGC,
		Options: options,
		GC:      gc,
	}, nil
}

func parseCommonOptions(args []string) (CommonOptions, error) {
	options := CommonOptions{}
	for i := 0; i < len(args); i++ {
		token := args[i]
		switch {
		case token == "--json":
			options.JSON = true
		case token == "--verbose":
			options.Verbose = true
		case token == "--state-file":
			if i+1 >= len(args) {
				return CommonOptions{}, NewCodedError(CodeUsage, "--state-file requires a value", nil)
			}
			options.StateFile = args[i+1]
			i++
		case strings.HasPrefix(token, "--state-file="):
			options.StateFile = strings.TrimPrefix(token, "--state-file=")
		default:
			return CommonOptions{}, NewCodedError(CodeUsage, fmt.Sprintf("unexpected extra args for command: %q", token), nil)
		}
	}
	return options, nil
}
