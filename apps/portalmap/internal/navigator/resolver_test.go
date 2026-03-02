package navigator

import (
	"reflect"
	"testing"
	"time"

	"github.com/un/portal/apps/portalmap/internal/state"
)

func TestActiveSuffixesIncludesOnlyActiveLeases(t *testing.T) {
	now := time.Now().UTC()
	snapshot := state.Snapshot{
		SchemaVersion: 1,
		UpdatedAt:     now,
		Repos: map[string]state.RepoState{
			"repo": {
				Services: map[string]state.ServiceLease{
					"active-1":   {LeaseStatus: "active", Suffix: 7},
					"active-dup": {LeaseStatus: "active", Suffix: 7},
					"active-2":   {LeaseStatus: "active", Suffix: 2},
					"inactive":   {LeaseStatus: "inactive", Suffix: 9},
					"invalid":    {LeaseStatus: "active", Suffix: 100},
				},
			},
		},
	}

	got := ActiveSuffixes(snapshot)
	want := []int{2, 7}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("expected suffixes %v, got %v", want, got)
	}
}

func TestSuffixFromAliasPort(t *testing.T) {
	suffix, err := SuffixFromAliasPort(3007, 3000)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if suffix != 7 {
		t.Fatalf("expected suffix 7, got %d", suffix)
	}

	if _, err := SuffixFromAliasPort(2999, 3000); err == nil {
		t.Fatal("expected error for out-of-band alias port")
	}
	if _, err := SuffixFromAliasPort(3100, 3000); err == nil {
		t.Fatal("expected error for suffix 100")
	}
}

func TestResolveTargetsOrderingAndPortSafety(t *testing.T) {
	now := time.Now().UTC()
	snapshot := state.Snapshot{
		SchemaVersion: 1,
		UpdatedAt:     now,
		Repos: map[string]state.RepoState{
			"repo-z": {
				RepoID:      "repo-z",
				PackageName: "zeta",
				Worktrees: map[string]state.WorktreeState{
					"wt-2": {WorktreeID: "wt-2", Path: "/zeta/one", Branch: "feature/z"},
				},
				Services: map[string]state.ServiceLease{
					"svc-z": {LeaseStatus: "active", WorktreeID: "wt-2", PackageName: "@zeta/web", Suffix: 5, Port: 3205},
				},
			},
			"repo-a": {
				RepoID:      "repo-a",
				PackageName: "alpha",
				Worktrees: map[string]state.WorktreeState{
					"wt-1": {WorktreeID: "wt-1", Path: "/alpha/two", Branch: "main"},
				},
				Services: map[string]state.ServiceLease{
					"svc-a":          {LeaseStatus: "active", WorktreeID: "wt-1", PackageName: "@alpha/web", Suffix: 5, Port: 3105},
					"svc-wrong-port": {LeaseStatus: "active", WorktreeID: "wt-1", PackageName: "@alpha/bad", Suffix: 5, Port: 5555},
					"svc-inactive":   {LeaseStatus: "inactive", WorktreeID: "wt-1", PackageName: "@alpha/inactive", Suffix: 5, Port: 3305},
				},
			},
		},
	}

	targets := ResolveTargets(snapshot, 5)
	if len(targets) != 2 {
		t.Fatalf("expected 2 safe active targets, got %d", len(targets))
	}

	if targets[0].RepoName != "alpha" || targets[0].Port != 3105 {
		t.Fatalf("unexpected first target ordering: %#v", targets[0])
	}
	if targets[1].RepoName != "zeta" || targets[1].Port != 3205 {
		t.Fatalf("unexpected second target ordering: %#v", targets[1])
	}

	if targets[0].WorktreePath == "" || targets[0].Branch == "" {
		t.Fatalf("expected worktree metadata on target, got %#v", targets[0])
	}
}
