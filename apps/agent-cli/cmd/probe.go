package cmd

import (
	"context"
	"errors"
	"flag"
	"io"
	"sort"
	"strings"
)

func probeHandler(ctx context.Context, args []string, stdout, stderr io.Writer, deps Deps) error {
	fs := flag.NewFlagSet("probe", flag.ContinueOnError)
	fs.SetOutput(stderr)
	probeType := fs.String("type", "readiness", "Probe type: readiness or liveness")
	if err := fs.Parse(args); err != nil {
		return errUsage
	}

	kind := strings.ToLower(strings.TrimSpace(*probeType))
	switch kind {
	case "readiness":
		status, err := collectStatus(ctx, deps)
		if err != nil {
			return newCommandError("readiness probe status", ExitCodeUnavailable, err)
		}
		if failed := readinessFailures(status); len(failed) > 0 {
			sort.Strings(failed)
			return newCommandError("readiness probe failed", ExitCodeUnavailable, errors.New(strings.Join(failed, ",")))
		}
		_, _ = io.WriteString(stdout, "ok\n")
		return nil
	case "liveness":
		_, _ = io.WriteString(stdout, "ok\n")
		return nil
	default:
		return errUsage
	}
}

func readinessFailures(status statusOutput) []string {
	failures := []string{}
	for _, check := range status.Checks {
		if check.Status == "fail" {
			failures = append(failures, check.Name)
		}
	}
	if status.Overall == "error" && len(failures) == 0 {
		failures = append(failures, "overall")
	}
	return failures
}
