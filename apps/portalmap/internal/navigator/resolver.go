package navigator

import (
	"fmt"
	"sort"

	"github.com/un/portal/apps/portalmap/internal/state"
)

const (
	DefaultAliasHost     = "127.0.0.1"
	DefaultAliasBasePort = 3000
)

type Target struct {
	RepoID       string
	RepoName     string
	WorktreeID   string
	WorktreePath string
	Branch       string
	PackageName  string
	Port         int
	Suffix       int
}

func ActiveSuffixes(snapshot state.Snapshot) []int {
	seen := map[int]struct{}{}
	for _, repo := range snapshot.Repos {
		for _, lease := range repo.Services {
			if lease.LeaseStatus != "active" {
				continue
			}
			if lease.Suffix < 0 || lease.Suffix > 99 {
				continue
			}
			seen[lease.Suffix] = struct{}{}
		}
	}

	suffixes := make([]int, 0, len(seen))
	for suffix := range seen {
		suffixes = append(suffixes, suffix)
	}
	sort.Ints(suffixes)
	return suffixes
}

func SuffixFromAliasPort(localPort int, aliasBasePort int) (int, error) {
	if aliasBasePort < 1 || aliasBasePort > 65535 {
		return 0, fmt.Errorf("alias base port %d is invalid", aliasBasePort)
	}
	suffix := localPort - aliasBasePort
	if suffix < 0 || suffix > 99 {
		return 0, fmt.Errorf("port %d is outside alias range", localPort)
	}
	return suffix, nil
}

func ResolveTargets(snapshot state.Snapshot, suffix int) []Target {
	if suffix < 0 || suffix > 99 {
		return nil
	}

	targets := make([]Target, 0)
	for repoID, repo := range snapshot.Repos {
		repoName := repo.PackageName
		if repoName == "" {
			repoName = repoID
		}

		for _, lease := range repo.Services {
			if lease.LeaseStatus != "active" {
				continue
			}
			if lease.Suffix != suffix {
				continue
			}
			if !isAllowedTargetPort(suffix, lease.Port) {
				continue
			}

			worktree := repo.Worktrees[lease.WorktreeID]
			targets = append(targets, Target{
				RepoID:       repoID,
				RepoName:     repoName,
				WorktreeID:   lease.WorktreeID,
				WorktreePath: worktree.Path,
				Branch:       worktree.Branch,
				PackageName:  lease.PackageName,
				Port:         lease.Port,
				Suffix:       lease.Suffix,
			})
		}
	}

	sort.Slice(targets, func(i int, j int) bool {
		left := targets[i]
		right := targets[j]

		if left.RepoName != right.RepoName {
			return left.RepoName < right.RepoName
		}
		if left.RepoID != right.RepoID {
			return left.RepoID < right.RepoID
		}
		if left.WorktreePath != right.WorktreePath {
			return left.WorktreePath < right.WorktreePath
		}
		if left.WorktreeID != right.WorktreeID {
			return left.WorktreeID < right.WorktreeID
		}
		if left.PackageName != right.PackageName {
			return left.PackageName < right.PackageName
		}
		return left.Port < right.Port
	})

	return targets
}

func isAllowedTargetPort(suffix int, port int) bool {
	if port < 3100 || port > 9999 {
		return false
	}
	if port%100 != suffix {
		return false
	}
	prefix := port / 100
	return prefix >= 31 && prefix <= 99
}
