package runtime

import "testing"

func TestMappingSyncApplierIgnoresDuplicateAndOutOfOrderUpdates(t *testing.T) {
	applier := NewMappingSyncApplier()

	_, changed := applier.ApplyUpdate(MappingUpdate{ID: "map-a", LocalPort: 3000, Revision: 2})
	if !changed {
		t.Fatalf("expected first update to change state")
	}

	snapshot, changed := applier.ApplyUpdate(MappingUpdate{ID: "map-a", LocalPort: 3010, Revision: 2})
	if changed {
		t.Fatalf("expected duplicate revision to be ignored")
	}
	if snapshot[0].LocalPort != 3000 {
		t.Fatalf("expected unchanged local port, got %d", snapshot[0].LocalPort)
	}

	snapshot, changed = applier.ApplyUpdate(MappingUpdate{ID: "map-a", LocalPort: 3020, Revision: 1})
	if changed {
		t.Fatalf("expected out-of-order update to be ignored")
	}
	if snapshot[0].LocalPort != 3000 {
		t.Fatalf("expected unchanged local port, got %d", snapshot[0].LocalPort)
	}
}

func TestMappingSyncApplierDeleteAndSnapshotReplacement(t *testing.T) {
	applier := NewMappingSyncApplier()
	snapshot := applier.ReplaceSnapshot([]Mapping{{ID: "map-a", LocalPort: 3000}, {ID: "map-b", LocalPort: 3100}})
	if len(snapshot) != 2 {
		t.Fatalf("expected two mappings, got %d", len(snapshot))
	}

	snapshot, changed := applier.ApplyUpdate(MappingUpdate{ID: "map-a", Deleted: true, Revision: 5})
	if !changed {
		t.Fatalf("expected delete to change state")
	}
	if len(snapshot) != 1 || snapshot[0].ID != "map-b" {
		t.Fatalf("expected only map-b after delete, got %#v", snapshot)
	}
}
