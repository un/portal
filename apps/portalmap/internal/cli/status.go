package cli

import (
	"encoding/json"
	"fmt"
	"io"
	"net"
	"os"
	"sort"
	"time"

	"github.com/un/portal/apps/portalmap/internal/config"
	"github.com/un/portal/apps/portalmap/internal/navigator"
	"github.com/un/portal/apps/portalmap/internal/state"
)

type statusReport struct {
	SchemaVersion   int                        `json:"schema_version"`
	GeneratedAt     time.Time                  `json:"generated_at"`
	StateFile       string                     `json:"state_file"`
	Summary         statusSummary              `json:"summary"`
	Repos           []statusRepo               `json:"repos"`
	Aliases         []statusAlias              `json:"aliases"`
	ServiceContract serviceContractDiagnostics `json:"service_contract"`
}

type statusSummary struct {
	RepoCount          int `json:"repo_count"`
	WorktreeCount      int `json:"worktree_count"`
	ActiveServiceCount int `json:"active_service_count"`
	CooldownCount      int `json:"cooldown_count"`
}

type statusRepo struct {
	RepoID     string           `json:"repo_id"`
	RepoName   string           `json:"repo_name"`
	Worktrees  []statusWorktree `json:"worktrees"`
	Services   int              `json:"services"`
	Active     int              `json:"active_services"`
	Cooldowns  int              `json:"cooldown_worktrees"`
	GitCommon  string           `json:"git_common_dir,omitempty"`
	PackageRef string           `json:"package_name,omitempty"`
}

type statusWorktree struct {
	WorktreeID               string          `json:"worktree_id"`
	Path                     string          `json:"path,omitempty"`
	Branch                   string          `json:"branch,omitempty"`
	Prefix                   int             `json:"prefix"`
	Status                   string          `json:"status"`
	HoldUntil                *time.Time      `json:"hold_until,omitempty"`
	CooldownRemainingSeconds int64           `json:"cooldown_remaining_seconds,omitempty"`
	Services                 []statusService `json:"services"`
	ActiveServiceCount       int             `json:"active_service_count"`
	InactiveServiceCount     int             `json:"inactive_service_count"`
	ExpiringWithinThirtySecs bool            `json:"expiring_within_thirty_seconds"`
}

type statusService struct {
	ServiceKey         string    `json:"service_key"`
	PackageName        string    `json:"package_name"`
	Suffix             int       `json:"suffix"`
	Port               int       `json:"port"`
	LeaseStatus        string    `json:"lease_status"`
	LastHeartbeatAt    time.Time `json:"last_heartbeat_at"`
	LeaseExpiresAt     time.Time `json:"lease_expires_at"`
	HeartbeatAgeMillis int64     `json:"heartbeat_age_ms"`
}

type statusAlias struct {
	Suffix      int    `json:"suffix"`
	AliasPort   int    `json:"alias_port"`
	TargetCount int    `json:"target_count"`
	Status      string `json:"status"`
	Message     string `json:"message,omitempty"`
}

func executeStatus(invocation Invocation, stdout io.Writer, stderr io.Writer) int {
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

	cwd, cwdErr := os.Getwd()
	contract := serviceContractDiagnostics{Services: []serviceContractEntry{}, WorkspacePatterns: configWorkspacePlaceholder(), EnvOptions: serviceContractEnvOptions{InjectURLs: true, InjectServicesJSON: true}}
	if cwdErr != nil {
		contract.DiscoveryErrors = append(contract.DiscoveryErrors, cwdErr.Error())
	} else {
		contract = collectServiceContractDiagnostics(cwd)
	}

	report := buildStatusReport(snapshot, paths.StateFile, contract, time.Now().UTC())

	if invocation.Options.JSON {
		encoded, err := json.MarshalIndent(report, "", "  ")
		if err != nil {
			WriteError(stderr, NewCodedError(CodeUsage, "failed to marshal status json", err))
			return 1
		}
		fmt.Fprintln(stdout, string(encoded))
		return 0
	}

	fmt.Fprintf(stdout, "portalmap status: repos=%d worktrees=%d active_services=%d cooldown=%d state_file=%s\n", report.Summary.RepoCount, report.Summary.WorktreeCount, report.Summary.ActiveServiceCount, report.Summary.CooldownCount, report.StateFile)
	for _, repo := range report.Repos {
		fmt.Fprintf(stdout, "- repo %s (%s): services=%d active=%d cooldown=%d\n", repo.RepoID, repo.RepoName, repo.Services, repo.Active, repo.Cooldowns)
		for _, worktree := range repo.Worktrees {
			if worktree.Status == "cooldown" {
				fmt.Fprintf(stdout, "  - worktree %s prefix=%d status=%s remaining=%ds active=%d inactive=%d\n", worktree.WorktreeID, worktree.Prefix, worktree.Status, worktree.CooldownRemainingSeconds, worktree.ActiveServiceCount, worktree.InactiveServiceCount)
			} else {
				fmt.Fprintf(stdout, "  - worktree %s prefix=%d status=%s active=%d inactive=%d\n", worktree.WorktreeID, worktree.Prefix, worktree.Status, worktree.ActiveServiceCount, worktree.InactiveServiceCount)
			}
		}
	}
	for _, alias := range report.Aliases {
		fmt.Fprintf(stdout, "- alias %02d (:%d) targets=%d status=%s\n", alias.Suffix, alias.AliasPort, alias.TargetCount, alias.Status)
	}
	if len(report.ServiceContract.DiscoveryErrors) > 0 {
		fmt.Fprintf(stdout, "- diagnostics warnings=%d (see status --json service_contract.discovery_errors)\n", len(report.ServiceContract.DiscoveryErrors))
	}
	if len(report.ServiceContract.MissingSuffixes) > 0 || len(report.ServiceContract.EnvCollisions) > 0 {
		fmt.Fprintf(stdout, "- contract: missing_suffixes=%d env_collisions=%d\n", len(report.ServiceContract.MissingSuffixes), len(report.ServiceContract.EnvCollisions))
	}
	return 0
}

func buildStatusReport(snapshot state.Snapshot, stateFile string, contract serviceContractDiagnostics, now time.Time) statusReport {
	repoIDs := make([]string, 0, len(snapshot.Repos))
	for repoID := range snapshot.Repos {
		repoIDs = append(repoIDs, repoID)
	}
	sort.Strings(repoIDs)

	result := statusReport{
		SchemaVersion:   state.SchemaVersionV1,
		GeneratedAt:     now,
		StateFile:       stateFile,
		Repos:           make([]statusRepo, 0, len(repoIDs)),
		Aliases:         []statusAlias{},
		ServiceContract: contract,
	}

	for _, repoID := range repoIDs {
		repo := snapshot.Repos[repoID]
		result.Summary.RepoCount++

		worktreeIDs := make([]string, 0, len(repo.Worktrees))
		for worktreeID := range repo.Worktrees {
			worktreeIDs = append(worktreeIDs, worktreeID)
		}
		sort.Strings(worktreeIDs)

		serviceByWorktree := map[string][]state.ServiceLease{}
		serviceKeys := make([]string, 0, len(repo.Services))
		for serviceKey := range repo.Services {
			serviceKeys = append(serviceKeys, serviceKey)
		}
		sort.Strings(serviceKeys)
		for _, serviceKey := range serviceKeys {
			lease := repo.Services[serviceKey]
			serviceByWorktree[lease.WorktreeID] = append(serviceByWorktree[lease.WorktreeID], lease)
		}

		repoReport := statusRepo{
			RepoID:     repoID,
			RepoName:   repoNameOrID(repoID, repo.PackageName),
			Worktrees:  make([]statusWorktree, 0, len(worktreeIDs)),
			Services:   len(repo.Services),
			GitCommon:  repo.GitCommonDir,
			PackageRef: repo.PackageName,
		}

		for _, worktreeID := range worktreeIDs {
			wt := repo.Worktrees[worktreeID]
			leases := serviceByWorktree[worktreeID]
			sort.Slice(leases, func(i int, j int) bool {
				if leases[i].PackageName != leases[j].PackageName {
					return leases[i].PackageName < leases[j].PackageName
				}
				return leases[i].ServiceKey < leases[j].ServiceKey
			})

			worktreeReport := statusWorktree{
				WorktreeID: worktreeID,
				Path:       wt.Path,
				Branch:     wt.Branch,
				Prefix:     wt.Prefix,
				Status:     wt.Status,
				HoldUntil:  wt.HoldUntil,
				Services:   make([]statusService, 0, len(leases)),
			}

			for _, lease := range leases {
				heartbeatAge := int64(0)
				if !lease.LastHeartbeatAt.IsZero() {
					heartbeatAge = now.Sub(lease.LastHeartbeatAt).Milliseconds()
					if heartbeatAge < 0 {
						heartbeatAge = 0
					}
				}
				if lease.LeaseStatus == "active" {
					worktreeReport.ActiveServiceCount++
					repoReport.Active++
					result.Summary.ActiveServiceCount++
				} else {
					worktreeReport.InactiveServiceCount++
				}
				if !lease.LeaseExpiresAt.IsZero() && lease.LeaseExpiresAt.After(now) && lease.LeaseExpiresAt.Sub(now) <= 30*time.Second {
					worktreeReport.ExpiringWithinThirtySecs = true
				}
				worktreeReport.Services = append(worktreeReport.Services, statusService{
					ServiceKey:         lease.ServiceKey,
					PackageName:        lease.PackageName,
					Suffix:             lease.Suffix,
					Port:               lease.Port,
					LeaseStatus:        lease.LeaseStatus,
					LastHeartbeatAt:    lease.LastHeartbeatAt,
					LeaseExpiresAt:     lease.LeaseExpiresAt,
					HeartbeatAgeMillis: heartbeatAge,
				})
			}

			if wt.Status == "cooldown" {
				repoReport.Cooldowns++
				result.Summary.CooldownCount++
				if wt.HoldUntil != nil {
					remaining := wt.HoldUntil.Sub(now)
					if remaining > 0 {
						worktreeReport.CooldownRemainingSeconds = int64(remaining.Round(time.Second) / time.Second)
					}
				}
			}

			repoReport.Worktrees = append(repoReport.Worktrees, worktreeReport)
			result.Summary.WorktreeCount++
		}

		result.Repos = append(result.Repos, repoReport)
	}

	activeSuffixes := navigator.ActiveSuffixes(snapshot)
	for _, suffix := range activeSuffixes {
		port := navigator.DefaultAliasBasePort + suffix
		status, message := classifyAliasPort(navigator.DefaultAliasHost, port)
		result.Aliases = append(result.Aliases, statusAlias{
			Suffix:      suffix,
			AliasPort:   port,
			TargetCount: len(navigator.ResolveTargets(snapshot, suffix)),
			Status:      status,
			Message:     message,
		})
	}

	return result
}

func classifyAliasPort(host string, port int) (string, string) {
	address := net.JoinHostPort(host, fmt.Sprintf("%d", port))
	listener, err := net.Listen("tcp", address)
	if err != nil {
		return "occupied", err.Error()
	}
	_ = listener.Close()
	return "available", ""
}

func repoNameOrID(repoID string, packageName string) string {
	if packageName != "" {
		return packageName
	}
	return repoID
}

func configWorkspacePlaceholder() config.WorkspacePatternDiagnostics {
	return config.WorkspacePatternDiagnostics{Patterns: []config.WorkspacePatternRecord{}}
}
