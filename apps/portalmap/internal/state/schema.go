package state

import (
	"encoding/json"
	"fmt"
	"time"
)

const SchemaVersionV1 = 1

type Snapshot struct {
	SchemaVersion int                  `json:"schema_version"`
	UpdatedAt     time.Time            `json:"updated_at"`
	Repos         map[string]RepoState `json:"repos"`
}

type RepoState struct {
	RepoID       string                   `json:"repo_id"`
	GitCommonDir string                   `json:"git_common_dir"`
	PackageName  string                   `json:"package_name"`
	Worktrees    map[string]WorktreeState `json:"worktrees"`
	Services     map[string]ServiceLease  `json:"services"`
}

type WorktreeState struct {
	WorktreeID string     `json:"worktree_id"`
	Path       string     `json:"path"`
	Branch     string     `json:"branch"`
	Prefix     int        `json:"prefix"`
	Status     string     `json:"status"`
	HoldUntil  *time.Time `json:"hold_until"`
	UpdatedAt  time.Time  `json:"updated_at"`
}

type ServiceLease struct {
	ServiceKey      string    `json:"service_key"`
	WorktreeID      string    `json:"worktree_id"`
	PackageName     string    `json:"package_name"`
	Suffix          int       `json:"suffix"`
	Port            int       `json:"port"`
	PID             int       `json:"pid"`
	PIDStartHint    time.Time `json:"pid_start_hint"`
	LeaseStatus     string    `json:"lease_status"`
	LastHeartbeatAt time.Time `json:"last_heartbeat_at"`
	LeaseExpiresAt  time.Time `json:"lease_expires_at"`
}

func NewSnapshot(now time.Time) Snapshot {
	return Snapshot{
		SchemaVersion: SchemaVersionV1,
		UpdatedAt:     now.UTC(),
		Repos:         map[string]RepoState{},
	}
}

func ParseSnapshot(raw []byte) (Snapshot, error) {
	var snapshot Snapshot
	if err := json.Unmarshal(raw, &snapshot); err != nil {
		return Snapshot{}, err
	}
	return snapshot, nil
}

func (s Snapshot) MarshalJSON() ([]byte, error) {
	type alias Snapshot
	if s.SchemaVersion == 0 {
		s.SchemaVersion = SchemaVersionV1
	}
	if s.Repos == nil {
		s.Repos = map[string]RepoState{}
	}
	return json.Marshal(alias(s))
}

func (s *Snapshot) UnmarshalJSON(data []byte) error {
	type alias Snapshot
	var raw struct {
		SchemaVersion *int `json:"schema_version"`
		alias
	}

	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}

	if raw.SchemaVersion == nil {
		return fmt.Errorf("schema_version is required")
	}
	if *raw.SchemaVersion != SchemaVersionV1 {
		return fmt.Errorf("unsupported schema_version %d", *raw.SchemaVersion)
	}

	*s = Snapshot(raw.alias)
	s.SchemaVersion = *raw.SchemaVersion
	if s.Repos == nil {
		s.Repos = map[string]RepoState{}
	}

	return nil
}
