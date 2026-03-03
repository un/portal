package cli

import (
	"encoding/json"
	"fmt"
	"io"
	"os"

	"github.com/un/portal/apps/portalmap/internal/state"
)

type doctorReport struct {
	SchemaVersion   int                        `json:"schema_version"`
	StateFile       string                     `json:"state_file"`
	OverallStatus   string                     `json:"overall_status"`
	Checks          []doctorCheck              `json:"checks"`
	ServiceContract serviceContractDiagnostics `json:"service_contract"`
	StateHealth     doctorStateHealth          `json:"state_health"`
}

type doctorCheck struct {
	ID          string `json:"id"`
	Status      string `json:"status"`
	Message     string `json:"message"`
	Remediation string `json:"remediation,omitempty"`
}

type doctorStateHealth struct {
	Readable  bool   `json:"readable"`
	RepoCount int    `json:"repo_count"`
	Error     string `json:"error,omitempty"`
}

func executeDoctor(invocation Invocation, stdout io.Writer, stderr io.Writer) int {
	paths, err := state.ResolvePaths(invocation.Options.StateFile)
	if err != nil {
		WriteError(stderr, NewCodedError(CodeUsage, "failed to resolve state file paths", err))
		return 1
	}

	store := state.NewStore(paths)
	snapshot, snapshotErr := store.ReadSnapshot()

	cwd, cwdErr := os.Getwd()
	contract := serviceContractDiagnostics{Services: []serviceContractEntry{}, WorkspacePatterns: configWorkspacePlaceholder(), EnvOptions: serviceContractEnvOptions{InjectURLs: true, InjectServicesJSON: true}}
	if cwdErr != nil {
		contract.DiscoveryErrors = append(contract.DiscoveryErrors, cwdErr.Error())
	} else {
		contract = collectServiceContractDiagnostics(cwd)
	}

	report := doctorReport{
		SchemaVersion:   state.SchemaVersionV1,
		StateFile:       paths.StateFile,
		Checks:          []doctorCheck{},
		ServiceContract: contract,
		StateHealth: doctorStateHealth{
			Readable:  snapshotErr == nil,
			RepoCount: len(snapshot.Repos),
		},
	}

	if snapshotErr != nil {
		report.StateHealth.Error = snapshotErr.Error()
		report.Checks = append(report.Checks, doctorCheck{
			ID:          "state_readable",
			Status:      "fail",
			Message:     "state file is not readable",
			Remediation: "run portalmap gc --repair --dry-run to inspect restoration options",
		})
	} else {
		report.Checks = append(report.Checks, doctorCheck{ID: "state_readable", Status: "pass", Message: "state file is readable"})
	}

	if len(contract.MissingSuffixes) > 0 {
		report.Checks = append(report.Checks, doctorCheck{
			ID:          "suffix_completeness",
			Status:      "fail",
			Message:     fmt.Sprintf("missing suffix for %d services", len(contract.MissingSuffixes)),
			Remediation: "set portalmap.suffix in each package.json or services.<name>.suffix in portalmap.config.json",
		})
	} else {
		report.Checks = append(report.Checks, doctorCheck{ID: "suffix_completeness", Status: "pass", Message: "all discovered services have suffixes"})
	}

	if len(contract.SuffixCollisions) > 0 || len(contract.SourceConflicts) > 0 {
		report.Checks = append(report.Checks, doctorCheck{
			ID:          "suffix_conflicts",
			Status:      "fail",
			Message:     "suffix collisions or source conflicts detected",
			Remediation: "make app and root suffix definitions consistent and unique across services",
		})
	} else {
		report.Checks = append(report.Checks, doctorCheck{ID: "suffix_conflicts", Status: "pass", Message: "no suffix conflicts detected"})
	}

	if len(contract.EnvCollisions) > 0 {
		report.Checks = append(report.Checks, doctorCheck{
			ID:          "env_collisions",
			Status:      "fail",
			Message:     fmt.Sprintf("normalized env collisions detected for %d tokens", len(contract.EnvCollisions)),
			Remediation: "rename colliding packages or adjust naming to produce unique normalized env tokens",
		})
	} else {
		report.Checks = append(report.Checks, doctorCheck{ID: "env_collisions", Status: "pass", Message: "normalized env tokens are unique"})
	}

	hasWorkspaceError := false
	hasWorkspaceWarning := false
	for _, issue := range contract.WorkspacePatterns.Issues {
		if issue.Severity == "error" {
			hasWorkspaceError = true
		}
		if issue.Severity == "warning" || issue.Severity == "info" {
			hasWorkspaceWarning = true
		}
	}
	if hasWorkspaceError {
		report.Checks = append(report.Checks, doctorCheck{
			ID:          "workspace_patterns",
			Status:      "fail",
			Message:     "workspace pattern errors detected",
			Remediation: "fix invalid workspace patterns or replace them with supported repository-relative globs",
		})
	} else if hasWorkspaceWarning {
		report.Checks = append(report.Checks, doctorCheck{
			ID:          "workspace_patterns",
			Status:      "warn",
			Message:     "workspace patterns include unsupported or partial syntax",
			Remediation: "replace advanced patterns with explicit include patterns listed in workspace diagnostics",
		})
	} else {
		report.Checks = append(report.Checks, doctorCheck{ID: "workspace_patterns", Status: "pass", Message: "workspace patterns are fully supported"})
	}

	if !contract.EnvOptions.InjectURLs || !contract.EnvOptions.InjectServicesJSON {
		report.Checks = append(report.Checks, doctorCheck{
			ID:          "env_payload_toggles",
			Status:      "warn",
			Message:     fmt.Sprintf("env payload toggles set: inject_urls=%t inject_services_json=%t", contract.EnvOptions.InjectURLs, contract.EnvOptions.InjectServicesJSON),
			Remediation: "set env.inject_urls=true and env.inject_services_json=true if your services require URL or JSON payload injection",
		})
	} else {
		report.Checks = append(report.Checks, doctorCheck{ID: "env_payload_toggles", Status: "pass", Message: "URL and services JSON env payloads are enabled"})
	}

	if len(contract.DiscoveryErrors) > 0 {
		report.Checks = append(report.Checks, doctorCheck{
			ID:          "diagnostics_discovery",
			Status:      "warn",
			Message:     fmt.Sprintf("diagnostics completed with %d discovery errors", len(contract.DiscoveryErrors)),
			Remediation: "resolve repository/config discovery errors in service_contract.discovery_errors",
		})
	}

	report.OverallStatus = overallDoctorStatus(report.Checks)

	if invocation.Options.JSON {
		encoded, err := json.MarshalIndent(report, "", "  ")
		if err != nil {
			WriteError(stderr, NewCodedError(CodeUsage, "failed to marshal doctor json", err))
			return 1
		}
		fmt.Fprintln(stdout, string(encoded))
	} else {
		fmt.Fprintf(stdout, "portalmap doctor: %s\n", report.OverallStatus)
		for _, check := range report.Checks {
			fmt.Fprintf(stdout, "- %s: %s (%s)\n", check.ID, check.Status, check.Message)
		}
	}

	if snapshotErr != nil && state.ErrorCode(snapshotErr) == state.CodeStateCorrupt {
		WriteError(stderr, NewCodedError(CodeStateCorrupt, "state file is corrupt", snapshotErr))
		return 1
	}

	if report.OverallStatus == "fail" {
		return 1
	}
	return 0
}

func overallDoctorStatus(checks []doctorCheck) string {
	status := "pass"
	for _, check := range checks {
		if check.Status == "fail" {
			return "fail"
		}
		if check.Status == "warn" {
			status = "warn"
		}
	}
	return status
}
