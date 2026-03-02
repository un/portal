package envmap

import (
	"encoding/json"
	"errors"
	"testing"
)

func TestBuildPayloadIncludesCoreSiblingAndJSONValues(t *testing.T) {
	payload, err := BuildPayload(map[string]int{
		"@portal/web": 7,
		"@portal/api": 1,
	}, BuildOptions{
		Prefix:             31,
		CurrentPackageName: "@portal/web",
		RepoID:             "repo-1",
		WorktreeID:         "wt-1",
		InjectURLs:         true,
		InjectServicesJSON: true,
	})
	if err != nil {
		t.Fatalf("build payload: %v", err)
	}

	overrides := payload.Overrides
	if overrides["PORT"] != "3107" {
		t.Fatalf("expected PORT=3107, got %q", overrides["PORT"])
	}
	if overrides["PORTALMAP_PREFIX"] != "31" {
		t.Fatalf("expected PORTALMAP_PREFIX=31, got %q", overrides["PORTALMAP_PREFIX"])
	}
	if overrides["PORTALMAP_SUFFIX"] != "07" {
		t.Fatalf("expected PORTALMAP_SUFFIX=07, got %q", overrides["PORTALMAP_SUFFIX"])
	}
	if overrides["PORTALMAP_REPO_ID"] != "repo-1" || overrides["PORTALMAP_WORKTREE_ID"] != "wt-1" {
		t.Fatalf("expected repo/worktree metadata, got repo=%q worktree=%q", overrides["PORTALMAP_REPO_ID"], overrides["PORTALMAP_WORKTREE_ID"])
	}
	if overrides["PORT_PORTAL_WEB"] != "3107" || overrides["PORT_PORTAL_API"] != "3101" {
		t.Fatalf("expected sibling PORT_* values, got web=%q api=%q", overrides["PORT_PORTAL_WEB"], overrides["PORT_PORTAL_API"])
	}
	if overrides["URL_PORTAL_WEB"] != "http://127.0.0.1:3107" || overrides["URL_PORTAL_API"] != "http://127.0.0.1:3101" {
		t.Fatalf("expected sibling URL_* values, got web=%q api=%q", overrides["URL_PORTAL_WEB"], overrides["URL_PORTAL_API"])
	}

	var blob map[string]ServiceRecord
	if err := json.Unmarshal([]byte(overrides["PORTALMAP_SERVICES_JSON"]), &blob); err != nil {
		t.Fatalf("unmarshal services json: %v", err)
	}
	if blob["@portal/web"].Port != 3107 || blob["@portal/api"].Port != 3101 {
		t.Fatalf("expected json ports to match sibling vars, blob=%v", blob)
	}
	if blob["@portal/api"].URL != overrides["URL_PORTAL_API"] {
		t.Fatalf("expected json URL to match URL var, got %q vs %q", blob["@portal/api"].URL, overrides["URL_PORTAL_API"])
	}
}

func TestBuildPayloadDetectsNormalizationCollisions(t *testing.T) {
	_, err := BuildPayload(map[string]int{
		"@portal/web": 7,
		"portal-web":  8,
	}, BuildOptions{
		Prefix:             31,
		CurrentPackageName: "@portal/web",
		InjectURLs:         true,
		InjectServicesJSON: true,
	})
	if err == nil {
		t.Fatal("expected collision error")
	}

	var collision *CollisionError
	if !errors.As(err, &collision) {
		t.Fatalf("expected CollisionError, got %T", err)
	}
}

func TestBuildPayloadTogglesOptionalContracts(t *testing.T) {
	payload, err := BuildPayload(map[string]int{
		"@portal/web": 7,
	}, BuildOptions{
		Prefix:             31,
		CurrentPackageName: "@portal/web",
		InjectURLs:         false,
		InjectServicesJSON: false,
	})
	if err != nil {
		t.Fatalf("build payload: %v", err)
	}

	if _, exists := payload.Overrides["URL_PORTAL_WEB"]; exists {
		t.Fatal("did not expect URL_PORTAL_WEB when inject_urls=false")
	}
	if _, exists := payload.Overrides["PORTALMAP_SERVICES_JSON"]; exists {
		t.Fatal("did not expect PORTALMAP_SERVICES_JSON when inject_services_json=false")
	}
}
