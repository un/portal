package cli

import (
	"encoding/json"
	"fmt"
	"io"

	"github.com/un/portal/apps/portalmap/internal/allocator"
	"github.com/un/portal/apps/portalmap/internal/state"
)

type gcCommandReport struct {
	SchemaVersion int                     `json:"schema_version"`
	StateFile     string                  `json:"state_file"`
	Cleanup       allocator.CleanupResult `json:"cleanup"`
	CleanupRan    bool                    `json:"cleanup_ran"`
	Repair        state.RepairReport      `json:"repair"`
	Warnings      []string                `json:"warnings,omitempty"`
	Message       string                  `json:"message"`
}

func executeGC(invocation Invocation, stdout io.Writer, stderr io.Writer) int {
	paths, err := state.ResolvePaths(invocation.Options.StateFile)
	if err != nil {
		WriteError(stderr, NewCodedError(CodeUsage, "failed to resolve state file paths", err))
		return 1
	}

	store := state.NewStore(paths)
	manager := allocator.NewManager(store)

	report := gcCommandReport{
		SchemaVersion: state.SchemaVersionV1,
		StateFile:     paths.StateFile,
		Warnings:      []string{},
	}

	cleanupResult, cleanupErr := manager.Cleanup()
	if cleanupErr == nil {
		report.Cleanup = cleanupResult
		report.CleanupRan = true
	} else if state.ErrorCode(cleanupErr) == state.CodeStateCorrupt {
		report.Warnings = append(report.Warnings, "cleanup skipped because state is corrupt")
	} else {
		switch state.ErrorCode(cleanupErr) {
		case state.CodeStateLockTimeout:
			WriteError(stderr, NewCodedError(CodeStateLockTimeout, "timed out acquiring state lock", cleanupErr))
		default:
			WriteError(stderr, NewCodedError(CodeUsage, "gc cleanup failed", cleanupErr))
		}
		return 1
	}

	repairOpts := state.RepairOptions{}
	if invocation.GC != nil {
		repairOpts.Restore = invocation.GC.Repair
		repairOpts.DryRun = invocation.GC.DryRun
	}
	repairReport, repairErr := store.Repair(repairOpts)
	if repairErr != nil {
		switch state.ErrorCode(repairErr) {
		case state.CodeStateCorrupt:
			WriteError(stderr, NewCodedError(CodeStateCorrupt, "state repair failed", repairErr))
		case state.CodeStateLockTimeout:
			WriteError(stderr, NewCodedError(CodeStateLockTimeout, "timed out acquiring state lock", repairErr))
		default:
			WriteError(stderr, NewCodedError(CodeUsage, "gc failed", repairErr))
		}
		return 1
	}
	report.Repair = repairReport

	if cleanupErr != nil && state.ErrorCode(cleanupErr) == state.CodeStateCorrupt && repairReport.Restored {
		postCleanup, postCleanupErr := manager.Cleanup()
		if postCleanupErr == nil {
			report.Cleanup = postCleanup
			report.CleanupRan = true
		} else {
			report.Warnings = append(report.Warnings, fmt.Sprintf("post-restore cleanup failed: %v", postCleanupErr))
		}
	}

	report.Message = fmt.Sprintf("cleanup expired_leases=%d expired_cooldowns=%d transitioned_to_cooldown=%d; repair=%s", report.Cleanup.ExpiredLeases, report.Cleanup.ExpiredCooldowns, report.Cleanup.TransitionedToCooldown, report.Repair.Message)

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
	for _, warning := range report.Warnings {
		fmt.Fprintf(stdout, "- warning: %s\n", warning)
	}
	return 0
}
