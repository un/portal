package allocator

import (
	"fmt"
	"time"

	"github.com/un/portal/apps/portalmap/internal/state"
)

type Manager struct {
	Store    *state.Store
	Now      func() time.Time
	PIDAlive func(pid int, pidStartHint time.Time) bool
}

type CleanupResult struct {
	ExpiredLeases          int
	ExpiredCooldowns       int
	TransitionedToCooldown int
}

func NewManager(store *state.Store) *Manager {
	return &Manager{
		Store:    store,
		Now:      time.Now,
		PIDAlive: alwaysAlive,
	}
}

func (m *Manager) Cleanup() (CleanupResult, error) {
	if m == nil || m.Store == nil {
		return CleanupResult{}, fmt.Errorf("allocator manager is not configured")
	}

	now := m.now().UTC()
	result := CleanupResult{}
	_, err := m.Store.Mutate(func(snapshot state.Snapshot) (state.Snapshot, error) {
		cleaned, counts := cleanupSnapshot(snapshot, now, m.pidAlive())
		result = counts
		cleaned.UpdatedAt = now
		return cleaned, nil
	})
	if err != nil {
		return CleanupResult{}, err
	}
	return result, nil
}

func cleanupSnapshot(snapshot state.Snapshot, now time.Time, pidAlive func(int, time.Time) bool) (state.Snapshot, CleanupResult) {
	if snapshot.Repos == nil {
		snapshot.Repos = map[string]state.RepoState{}
	}

	result := CleanupResult{}
	for repoID, repo := range snapshot.Repos {
		if repo.Worktrees == nil {
			repo.Worktrees = map[string]state.WorktreeState{}
		}
		if repo.Services == nil {
			repo.Services = map[string]state.ServiceLease{}
		}

		activeCounts := map[string]int{}
		for serviceKey, lease := range repo.Services {
			if lease.LeaseStatus != LeaseStatusActive {
				continue
			}
			if leaseIsStale(lease, now, pidAlive) {
				lease.LeaseStatus = LeaseStatusInactive
				lease.LeaseExpiresAt = now
				repo.Services[serviceKey] = lease
				result.ExpiredLeases++
				continue
			}
			activeCounts[lease.WorktreeID]++
		}

		for worktreeID, worktree := range repo.Worktrees {
			if activeCounts[worktreeID] > 0 {
				worktree.Status = WorktreeStatusActive
				worktree.HoldUntil = nil
				worktree.UpdatedAt = now
				repo.Worktrees[worktreeID] = worktree
				continue
			}

			switch worktree.Status {
			case WorktreeStatusActive:
				holdUntil := now.Add(CooldownHoldDuration)
				worktree.Status = WorktreeStatusCooldown
				worktree.HoldUntil = &holdUntil
				worktree.UpdatedAt = now
				repo.Worktrees[worktreeID] = worktree
				result.TransitionedToCooldown++
			case WorktreeStatusCooldown:
				if worktree.HoldUntil == nil || !worktree.HoldUntil.After(now) {
					worktree.Status = WorktreeStatusFree
					worktree.Prefix = 0
					worktree.HoldUntil = nil
					worktree.UpdatedAt = now
					repo.Worktrees[worktreeID] = worktree
					result.ExpiredCooldowns++
				}
			case "":
				worktree.Status = WorktreeStatusFree
				worktree.HoldUntil = nil
				worktree.UpdatedAt = now
				repo.Worktrees[worktreeID] = worktree
			}
		}

		snapshot.Repos[repoID] = repo
	}

	return snapshot, result
}

func leaseIsStale(lease state.ServiceLease, now time.Time, pidAlive func(int, time.Time) bool) bool {
	if !lease.LeaseExpiresAt.IsZero() && !lease.LeaseExpiresAt.After(now) {
		return true
	}
	if !lease.LastHeartbeatAt.IsZero() && now.Sub(lease.LastHeartbeatAt) > LeaseExpiryThreshold {
		return true
	}
	if pidAlive == nil {
		return false
	}
	return !pidAlive(lease.PID, lease.PIDStartHint)
}

func alwaysAlive(int, time.Time) bool {
	return true
}

func (m *Manager) now() time.Time {
	if m.Now != nil {
		return m.Now()
	}
	return time.Now()
}

func (m *Manager) pidAlive() func(int, time.Time) bool {
	if m.PIDAlive != nil {
		return m.PIDAlive
	}
	return alwaysAlive
}
