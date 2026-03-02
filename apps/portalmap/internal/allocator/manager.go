package allocator

import (
	"fmt"
	"time"

	"github.com/un/portal/apps/portalmap/internal/identity"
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

type AllocationSource string

const (
	AllocationSourceActiveReuse AllocationSource = "active_reuse"
	AllocationSourceCooldown    AllocationSource = "cooldown_reclaim"
	AllocationSourceFresh       AllocationSource = "fresh"
)

type StartRequest struct {
	RepoID             string
	GitCommonDir       string
	RepoPackageName    string
	WorktreeID         string
	WorktreePath       string
	WorktreeBranch     string
	ServicePackageName string
	ServiceKey         string
	Suffix             int
	PID                int
	PIDStartHint       time.Time
}

type StartResult struct {
	ServiceKey string
	Prefix     int
	Port       int
	Source     AllocationSource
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

func (m *Manager) StartLease(req StartRequest) (StartResult, error) {
	if m == nil || m.Store == nil {
		return StartResult{}, fmt.Errorf("allocator manager is not configured")
	}
	if req.RepoID == "" || req.WorktreeID == "" || req.ServicePackageName == "" {
		return StartResult{}, fmt.Errorf("repo_id, worktree_id, and service package name are required")
	}
	if req.Suffix < 0 || req.Suffix > 99 {
		return StartResult{}, fmt.Errorf("suffix %d is outside 00..99", req.Suffix)
	}

	now := m.now().UTC()
	serviceKey := req.ServiceKey
	if serviceKey == "" {
		serviceKey = identity.ServiceKey(req.WorktreeID, req.ServicePackageName)
	}

	result := StartResult{}
	_, err := m.Store.Mutate(func(snapshot state.Snapshot) (state.Snapshot, error) {
		cleaned, _ := cleanupSnapshot(snapshot, now, m.pidAlive())
		snapshot = cleaned

		repo := snapshot.Repos[req.RepoID]
		if repo.RepoID == "" {
			repo = state.RepoState{
				RepoID:       req.RepoID,
				GitCommonDir: req.GitCommonDir,
				PackageName:  req.RepoPackageName,
				Worktrees:    map[string]state.WorktreeState{},
				Services:     map[string]state.ServiceLease{},
			}
		}
		if repo.Worktrees == nil {
			repo.Worktrees = map[string]state.WorktreeState{}
		}
		if repo.Services == nil {
			repo.Services = map[string]state.ServiceLease{}
		}

		prefix, source := choosePrefixForStart(snapshot, req.RepoID, req.WorktreeID, now)
		port := prefix*100 + req.Suffix

		worktree := repo.Worktrees[req.WorktreeID]
		worktree.WorktreeID = req.WorktreeID
		worktree.Path = req.WorktreePath
		worktree.Branch = req.WorktreeBranch
		worktree.Prefix = prefix
		worktree.Status = WorktreeStatusActive
		worktree.HoldUntil = nil
		worktree.UpdatedAt = now
		repo.Worktrees[req.WorktreeID] = worktree

		repo.Services[serviceKey] = state.ServiceLease{
			ServiceKey:      serviceKey,
			WorktreeID:      req.WorktreeID,
			PackageName:     req.ServicePackageName,
			Suffix:          req.Suffix,
			Port:            port,
			PID:             req.PID,
			PIDStartHint:    req.PIDStartHint.UTC(),
			LeaseStatus:     LeaseStatusActive,
			LastHeartbeatAt: now,
			LeaseExpiresAt:  now.Add(LeaseExpiryThreshold),
		}

		snapshot.Repos[req.RepoID] = repo
		snapshot.UpdatedAt = now

		result = StartResult{
			ServiceKey: serviceKey,
			Prefix:     prefix,
			Port:       port,
			Source:     source,
		}
		return snapshot, nil
	})
	if err != nil {
		return StartResult{}, err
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

func choosePrefixForStart(snapshot state.Snapshot, repoID string, worktreeID string, now time.Time) (int, AllocationSource) {
	repo := snapshot.Repos[repoID]
	if worktree, ok := repo.Worktrees[worktreeID]; ok && worktree.Status == WorktreeStatusActive && worktree.Prefix >= PrefixPoolMin && worktree.Prefix <= PrefixPoolMax {
		return worktree.Prefix, AllocationSourceActiveReuse
	}
	if worktree, ok := repo.Worktrees[worktreeID]; ok && worktree.Status == WorktreeStatusCooldown && worktree.Prefix >= PrefixPoolMin && worktree.Prefix <= PrefixPoolMax {
		if worktree.HoldUntil != nil && worktree.HoldUntil.After(now) {
			return worktree.Prefix, AllocationSourceCooldown
		}
	}

	blocked := map[int]struct{}{}
	for _, candidateRepo := range snapshot.Repos {
		for _, worktree := range candidateRepo.Worktrees {
			if worktree.Status != WorktreeStatusActive {
				continue
			}
			if worktree.Prefix < PrefixPoolMin || worktree.Prefix > PrefixPoolMax {
				continue
			}
			blocked[worktree.Prefix] = struct{}{}
		}
	}

	for prefix := PrefixPoolMin; prefix <= PrefixPoolMax; prefix++ {
		if _, used := blocked[prefix]; used {
			continue
		}
		return prefix, AllocationSourceFresh
	}

	return PrefixPoolMax, AllocationSourceFresh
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
