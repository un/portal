package allocator

import (
	"fmt"
	"syscall"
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
	AvoidPrefixes      []int
}

type StartResult struct {
	ServiceKey string
	Prefix     int
	Port       int
	Source     AllocationSource
}

type HeartbeatRequest struct {
	RepoID             string
	WorktreeID         string
	ServicePackageName string
	ServiceKey         string
	PID                int
	PIDStartHint       time.Time
}

type HeartbeatResult struct {
	ServiceKey     string
	LeaseExpiresAt time.Time
}

type StopRequest struct {
	RepoID             string
	WorktreeID         string
	ServicePackageName string
	ServiceKey         string
}

type StopResult struct {
	ServiceKey           string
	LeaseFound           bool
	TransitionedCooldown bool
	CooldownHoldUntil    *time.Time
}

func NewManager(store *state.Store) *Manager {
	return &Manager{
		Store:    store,
		Now:      time.Now,
		PIDAlive: processAlive,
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
	pidStartHint := req.PIDStartHint.UTC()
	if pidStartHint.IsZero() {
		pidStartHint = now
	}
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
		if req.GitCommonDir != "" {
			repo.GitCommonDir = req.GitCommonDir
		}
		if req.RepoPackageName != "" {
			repo.PackageName = req.RepoPackageName
		}
		if repo.Worktrees == nil {
			repo.Worktrees = map[string]state.WorktreeState{}
		}
		if repo.Services == nil {
			repo.Services = map[string]state.ServiceLease{}
		}

		prefix, source, allocErr := choosePrefixForStart(snapshot, req.RepoID, req.WorktreeID, now, req.AvoidPrefixes)
		if allocErr != nil {
			return snapshot, allocErr
		}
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
			PIDStartHint:    pidStartHint,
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

func (m *Manager) Heartbeat(req HeartbeatRequest) (HeartbeatResult, error) {
	if m == nil || m.Store == nil {
		return HeartbeatResult{}, fmt.Errorf("allocator manager is not configured")
	}
	if req.RepoID == "" {
		return HeartbeatResult{}, fmt.Errorf("repo_id is required")
	}
	serviceKey := req.ServiceKey
	if serviceKey == "" {
		if req.WorktreeID == "" || req.ServicePackageName == "" {
			return HeartbeatResult{}, fmt.Errorf("service_key or worktree_id + service package name is required")
		}
		serviceKey = identity.ServiceKey(req.WorktreeID, req.ServicePackageName)
	}

	now := m.now().UTC()
	result := HeartbeatResult{}
	_, err := m.Store.Mutate(func(snapshot state.Snapshot) (state.Snapshot, error) {
		cleaned, _ := cleanupSnapshot(snapshot, now, m.pidAlive())
		snapshot = cleaned

		repo, ok := snapshot.Repos[req.RepoID]
		if !ok {
			return snapshot, NewCodedError(CodeInvariantViolation, fmt.Sprintf("repo %q not found for heartbeat", req.RepoID), nil)
		}
		lease, ok := repo.Services[serviceKey]
		if !ok || lease.LeaseStatus != LeaseStatusActive {
			return snapshot, NewCodedError(CodeInvariantViolation, fmt.Sprintf("active lease %q not found for heartbeat", serviceKey), nil)
		}

		lease.LastHeartbeatAt = now
		lease.LeaseExpiresAt = now.Add(LeaseExpiryThreshold)
		if req.PID > 0 {
			lease.PID = req.PID
		}
		if !req.PIDStartHint.IsZero() {
			lease.PIDStartHint = req.PIDStartHint.UTC()
		}
		repo.Services[serviceKey] = lease

		if worktree, exists := repo.Worktrees[lease.WorktreeID]; exists {
			worktree.Status = WorktreeStatusActive
			worktree.HoldUntil = nil
			worktree.UpdatedAt = now
			repo.Worktrees[lease.WorktreeID] = worktree
		}

		snapshot.Repos[req.RepoID] = repo
		snapshot.UpdatedAt = now

		result = HeartbeatResult{
			ServiceKey:     serviceKey,
			LeaseExpiresAt: lease.LeaseExpiresAt,
		}
		return snapshot, nil
	})
	if err != nil {
		return HeartbeatResult{}, err
	}
	return result, nil
}

func (m *Manager) StopLease(req StopRequest) (StopResult, error) {
	if m == nil || m.Store == nil {
		return StopResult{}, fmt.Errorf("allocator manager is not configured")
	}
	if req.RepoID == "" {
		return StopResult{}, fmt.Errorf("repo_id is required")
	}
	serviceKey := req.ServiceKey
	if serviceKey == "" {
		if req.WorktreeID == "" || req.ServicePackageName == "" {
			return StopResult{}, fmt.Errorf("service_key or worktree_id + service package name is required")
		}
		serviceKey = identity.ServiceKey(req.WorktreeID, req.ServicePackageName)
	}

	now := m.now().UTC()
	result := StopResult{ServiceKey: serviceKey}
	_, err := m.Store.Mutate(func(snapshot state.Snapshot) (state.Snapshot, error) {
		cleaned, _ := cleanupSnapshot(snapshot, now, m.pidAlive())
		snapshot = cleaned

		repo, ok := snapshot.Repos[req.RepoID]
		if !ok {
			return snapshot, nil
		}
		lease, ok := repo.Services[serviceKey]
		if !ok {
			snapshot.Repos[req.RepoID] = repo
			snapshot.UpdatedAt = now
			return snapshot, nil
		}

		result.LeaseFound = true
		lease.LeaseStatus = LeaseStatusInactive
		lease.LeaseExpiresAt = now
		repo.Services[serviceKey] = lease

		activeOnWorktree := false
		for _, candidateLease := range repo.Services {
			if candidateLease.WorktreeID == lease.WorktreeID && candidateLease.LeaseStatus == LeaseStatusActive {
				activeOnWorktree = true
				break
			}
		}

		if !activeOnWorktree {
			worktree := repo.Worktrees[lease.WorktreeID]
			if worktree.WorktreeID == "" {
				worktree.WorktreeID = lease.WorktreeID
			}
			holdUntil := now.Add(CooldownHoldDuration)
			worktree.Status = WorktreeStatusCooldown
			worktree.HoldUntil = &holdUntil
			worktree.UpdatedAt = now
			repo.Worktrees[lease.WorktreeID] = worktree
			result.TransitionedCooldown = true
			holdCopy := holdUntil
			result.CooldownHoldUntil = &holdCopy
		}

		snapshot.Repos[req.RepoID] = repo
		snapshot.UpdatedAt = now
		return snapshot, nil
	})
	if err != nil {
		return StopResult{}, err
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

func processAlive(pid int, _ time.Time) bool {
	if pid <= 0 {
		return false
	}
	err := syscall.Kill(pid, 0)
	if err == nil {
		return true
	}
	return err == syscall.EPERM
}

func choosePrefixForStart(snapshot state.Snapshot, repoID string, worktreeID string, now time.Time, avoidPrefixes []int) (int, AllocationSource, error) {
	avoided := map[int]struct{}{}
	for _, prefix := range avoidPrefixes {
		if prefix >= PrefixPoolMin && prefix <= PrefixPoolMax {
			avoided[prefix] = struct{}{}
		}
	}

	repo := snapshot.Repos[repoID]
	if worktree, ok := repo.Worktrees[worktreeID]; ok && worktree.Status == WorktreeStatusActive {
		if worktree.Prefix < PrefixPoolMin || worktree.Prefix > PrefixPoolMax {
			return 0, "", NewCodedError(CodeInvariantViolation, fmt.Sprintf("active worktree %q has invalid prefix %d", worktreeID, worktree.Prefix), nil)
		}
		if _, skip := avoided[worktree.Prefix]; !skip {
			return worktree.Prefix, AllocationSourceActiveReuse, nil
		}
	}
	if worktree, ok := repo.Worktrees[worktreeID]; ok && worktree.Status == WorktreeStatusCooldown {
		if worktree.Prefix < PrefixPoolMin || worktree.Prefix > PrefixPoolMax {
			return 0, "", NewCodedError(CodeInvariantViolation, fmt.Sprintf("cooldown worktree %q has invalid prefix %d", worktreeID, worktree.Prefix), nil)
		}
		if worktree.HoldUntil != nil && worktree.HoldUntil.After(now) {
			if _, skip := avoided[worktree.Prefix]; !skip {
				return worktree.Prefix, AllocationSourceCooldown, nil
			}
		}
	}

	blocked := map[int]string{}
	for candidateRepoID, candidateRepo := range snapshot.Repos {
		for candidateWorktreeID, worktree := range candidateRepo.Worktrees {
			isBlocked := worktree.Status == WorktreeStatusActive
			if worktree.Status == WorktreeStatusCooldown {
				isBlocked = worktree.HoldUntil != nil && worktree.HoldUntil.After(now)
			}
			if isBlocked && candidateRepoID == repoID && candidateWorktreeID == worktreeID {
				if _, skip := avoided[worktree.Prefix]; skip {
					isBlocked = false
				}
			}
			if !isBlocked {
				continue
			}
			if worktree.Prefix < PrefixPoolMin || worktree.Prefix > PrefixPoolMax {
				return 0, "", NewCodedError(CodeInvariantViolation, fmt.Sprintf("worktree %q has blocked out-of-range prefix %d", candidateWorktreeID, worktree.Prefix), nil)
			}
			owner := candidateRepoID + "/" + candidateWorktreeID
			if existingOwner, exists := blocked[worktree.Prefix]; exists && existingOwner != owner {
				return 0, "", NewCodedError(CodeInvariantViolation, fmt.Sprintf("prefix %d is blocked by multiple worktrees (%s and %s)", worktree.Prefix, existingOwner, owner), nil)
			}
			blocked[worktree.Prefix] = owner
		}
	}

	for prefix := PrefixPoolMin; prefix <= PrefixPoolMax; prefix++ {
		if _, skip := avoided[prefix]; skip {
			continue
		}
		if _, used := blocked[prefix]; used {
			continue
		}
		return prefix, AllocationSourceFresh, nil
	}

	return 0, "", NewCodedError(CodePrefixPoolExhausted, fmt.Sprintf("no prefixes available in %d..%d (blocked=%d avoided=%d)", PrefixPoolMin, PrefixPoolMax, len(blocked), len(avoided)), nil)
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
