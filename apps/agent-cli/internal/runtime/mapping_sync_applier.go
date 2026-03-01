package runtime

import (
	"sort"
	"sync"
)

type MappingUpdate struct {
	ID        string
	LocalPort uint16
	Revision  uint64
	Deleted   bool
	Topic     string
	Version   string
	Drain     bool
}

type mappingState struct {
	mapping  Mapping
	revision uint64
}

type MappingSyncApplier struct {
	mu    sync.Mutex
	state map[string]mappingState
}

func NewMappingSyncApplier() *MappingSyncApplier {
	return &MappingSyncApplier{state: map[string]mappingState{}}
}

func (a *MappingSyncApplier) ReplaceSnapshot(mappings []Mapping) []Mapping {
	a.mu.Lock()
	defer a.mu.Unlock()

	next := map[string]mappingState{}
	for _, mapping := range mappings {
		if mapping.ID == "" {
			continue
		}
		state := mappingState{mapping: mapping}
		if existing, ok := a.state[mapping.ID]; ok {
			state.revision = existing.revision
		}
		next[mapping.ID] = state
	}
	a.state = next

	return snapshotFromState(a.state)
}

func (a *MappingSyncApplier) ApplyUpdate(update MappingUpdate) ([]Mapping, bool) {
	a.mu.Lock()
	defer a.mu.Unlock()

	id := update.ID
	if id == "" {
		return snapshotFromState(a.state), false
	}

	current, exists := a.state[id]
	if update.Revision > 0 && exists && update.Revision <= current.revision {
		return snapshotFromState(a.state), false
	}

	if update.Deleted {
		if !exists {
			return snapshotFromState(a.state), false
		}
		delete(a.state, id)
		return snapshotFromState(a.state), true
	}

	revision := update.Revision
	if revision == 0 {
		revision = current.revision + 1
	}
	a.state[id] = mappingState{
		mapping:  Mapping{ID: id, LocalPort: update.LocalPort},
		revision: revision,
	}

	return snapshotFromState(a.state), true
}

func snapshotFromState(state map[string]mappingState) []Mapping {
	keys := make([]string, 0, len(state))
	for key := range state {
		keys = append(keys, key)
	}
	sort.Strings(keys)

	mappings := make([]Mapping, 0, len(keys))
	for _, key := range keys {
		mappings = append(mappings, state[key].mapping)
	}
	return mappings
}
