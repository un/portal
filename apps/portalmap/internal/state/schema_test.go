package state

import (
	"encoding/json"
	"testing"
	"time"
)

func TestSnapshotRoundTrip(t *testing.T) {
	now := time.Date(2026, 3, 1, 0, 0, 0, 0, time.UTC)
	hb := now.Add(10 * time.Second)
	exp := now.Add(40 * time.Second)

	snapshot := NewSnapshot(now)
	snapshot.Repos["repo_abc"] = RepoState{
		RepoID:       "repo_abc",
		GitCommonDir: "/tmp/repo/.git",
		PackageName:  "portal-monorepo",
		Worktrees: map[string]WorktreeState{
			"wt_123": {
				WorktreeID: "wt_123",
				Path:       "/tmp/repo-wt",
				Branch:     "feature/x",
				Prefix:     31,
				Status:     "active",
				UpdatedAt:  now,
			},
		},
		Services: map[string]ServiceLease{
			"svc_1": {
				ServiceKey:      "wt_123|@portal/web",
				WorktreeID:      "wt_123",
				PackageName:     "@portal/web",
				Suffix:          0,
				Port:            3100,
				PID:             12345,
				PIDStartHint:    now,
				LeaseStatus:     "active",
				LastHeartbeatAt: hb,
				LeaseExpiresAt:  exp,
			},
		},
	}

	raw, err := json.Marshal(snapshot)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}

	parsed, err := ParseSnapshot(raw)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}

	if parsed.SchemaVersion != SchemaVersionV1 {
		t.Fatalf("expected schema version %d, got %d", SchemaVersionV1, parsed.SchemaVersion)
	}

	repo := parsed.Repos["repo_abc"]
	if repo.RepoID != "repo_abc" {
		t.Fatalf("unexpected repo id: %q", repo.RepoID)
	}

	svc := repo.Services["svc_1"]
	if svc.Port != 3100 || svc.Suffix != 0 {
		t.Fatalf("unexpected service payload: %+v", svc)
	}
}

func TestSnapshotRequiresSchemaVersion(t *testing.T) {
	_, err := ParseSnapshot([]byte(`{"updated_at":"2026-03-01T00:00:00Z","repos":{}}`))
	if err == nil {
		t.Fatal("expected missing schema_version error")
	}
}

func TestSnapshotRejectsUnsupportedSchemaVersion(t *testing.T) {
	_, err := ParseSnapshot([]byte(`{"schema_version":2,"updated_at":"2026-03-01T00:00:00Z","repos":{}}`))
	if err == nil {
		t.Fatal("expected unsupported schema_version error")
	}
}

func TestSnapshotBackwardCompatibleV1Shape(t *testing.T) {
	raw := []byte(`{
		"schema_version":1,
		"updated_at":"2026-03-01T00:00:00Z",
		"repos":{
			"repo":{
				"repo_id":"repo",
				"git_common_dir":"/tmp/repo/.git",
				"package_name":"portal",
				"worktrees":{},
				"services":{
					"svc":{
						"service_key":"wt|svc",
						"worktree_id":"wt",
						"package_name":"svc",
						"suffix":0,
						"port":3100,
						"pid":12345,
						"lease_status":"active",
						"last_heartbeat_at":"2026-03-01T00:00:10Z",
						"lease_expires_at":"2026-03-01T00:00:40Z"
					}
				}
			}
		}
	}`)

	snapshot, err := ParseSnapshot(raw)
	if err != nil {
		t.Fatalf("parse v1 snapshot: %v", err)
	}

	repo := snapshot.Repos["repo"]
	svc := repo.Services["svc"]
	if svc.ServiceKey != "wt|svc" {
		t.Fatalf("unexpected service key %q", svc.ServiceKey)
	}
}
