package runtime

import (
	"context"
	"errors"
	"fmt"
	"net"
	"sort"
	"strconv"
	"strings"
	"sync"
)

type listenFunc func(network, address string) (net.Listener, error)

type PortConflictPolicy string

const (
	PortConflictPolicyFail  PortConflictPolicy = "fail"
	PortConflictPolicySkip  PortConflictPolicy = "skip"
	PortConflictPolicyRemap PortConflictPolicy = "remap"
)

var ErrLocalPortConflict = errors.New("local port conflict")

type PortConflict struct {
	MappingID     string
	RequestedPort uint16
	AssignedPort  uint16
	Policy        PortConflictPolicy
	Reason        string
}

type LocalBindManager struct {
	mu               sync.Mutex
	bindHost         string
	listen           listenFunc
	listeners        map[uint16]net.Listener
	boundsByMapping  map[string]uint16
	requestedByMap   map[string]uint16
	conflicts        []PortConflict
	ConflictPolicy   PortConflictPolicy
	RemapRangeStart  uint16
	RemapRangeFinish uint16
}

func NewLocalBindManager() *LocalBindManager {
	return &LocalBindManager{
		bindHost:         "127.0.0.1",
		listen:           net.Listen,
		listeners:        map[uint16]net.Listener{},
		boundsByMapping:  map[string]uint16{},
		requestedByMap:   map[string]uint16{},
		ConflictPolicy:   PortConflictPolicyFail,
		RemapRangeStart:  20000,
		RemapRangeFinish: 29999,
	}
}

func (m *LocalBindManager) ApplyMappings(_ context.Context, mappings []Mapping) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.conflicts = nil

	desiredByID := map[string]Mapping{}
	for _, mapping := range mappings {
		if mapping.ID == "" {
			continue
		}
		if mapping.LocalPort == 0 {
			continue
		}
		desiredByID[mapping.ID] = mapping
	}

	ids := make([]string, 0, len(desiredByID))
	for id := range desiredByID {
		ids = append(ids, id)
	}
	sort.Strings(ids)

	for mappingID, port := range m.boundsByMapping {
		if _, ok := desiredByID[mappingID]; ok {
			continue
		}
		if listener, ok := m.listeners[port]; ok {
			_ = listener.Close()
			delete(m.listeners, port)
		}
		delete(m.boundsByMapping, mappingID)
		delete(m.requestedByMap, mappingID)
	}

	for _, id := range ids {
		mapping := desiredByID[id]

		if prevRequested, ok := m.requestedByMap[id]; ok {
			if prevRequested == mapping.LocalPort {
				continue
			}
			if prevPort, ok := m.boundsByMapping[id]; ok {
				if listener, ok := m.listeners[prevPort]; ok {
					_ = listener.Close()
					delete(m.listeners, prevPort)
				}
				delete(m.boundsByMapping, id)
			}
			delete(m.requestedByMap, id)
		}

		assigned, listener, err := m.openWithPolicy(mapping)
		if err != nil {
			return err
		}
		if listener == nil {
			continue
		}

		m.listeners[assigned] = listener
		m.boundsByMapping[id] = assigned
		m.requestedByMap[id] = mapping.LocalPort
	}

	return nil
}

func (m *LocalBindManager) LastConflicts() []PortConflict {
	m.mu.Lock()
	defer m.mu.Unlock()
	return append([]PortConflict{}, m.conflicts...)
}

func (m *LocalBindManager) openWithPolicy(mapping Mapping) (uint16, net.Listener, error) {
	requested := mapping.LocalPort
	listener, err := m.tryListen(requested)
	if err == nil {
		return requested, listener, nil
	}

	if !errors.Is(err, ErrLocalPortConflict) {
		return 0, nil, err
	}

	policy := m.ConflictPolicy
	if policy == "" {
		policy = PortConflictPolicyFail
	}

	switch policy {
	case PortConflictPolicySkip:
		m.conflicts = append(m.conflicts, PortConflict{MappingID: mapping.ID, RequestedPort: requested, Policy: policy, Reason: err.Error()})
		return 0, nil, nil
	case PortConflictPolicyRemap:
		assigned, remapListener, remapErr := m.tryRemap(mapping)
		if remapErr != nil {
			return 0, nil, remapErr
		}
		m.conflicts = append(m.conflicts, PortConflict{MappingID: mapping.ID, RequestedPort: requested, AssignedPort: assigned, Policy: policy, Reason: "remapped due to local conflict"})
		return assigned, remapListener, nil
	default:
		m.conflicts = append(m.conflicts, PortConflict{MappingID: mapping.ID, RequestedPort: requested, Policy: PortConflictPolicyFail, Reason: err.Error()})
		return 0, nil, fmt.Errorf("%w: mapping %s requested localhost port %d", ErrLocalPortConflict, mapping.ID, requested)
	}
}

func (m *LocalBindManager) tryRemap(mapping Mapping) (uint16, net.Listener, error) {
	start := m.RemapRangeStart
	finish := m.RemapRangeFinish
	if start == 0 || finish == 0 || finish < start {
		start = 20000
		finish = 29999
	}

	for port := int(start); port <= int(finish); port++ {
		candidate := uint16(port)
		if candidate == mapping.LocalPort {
			continue
		}
		listener, err := m.tryListen(candidate)
		if err == nil {
			return candidate, listener, nil
		}
		if errors.Is(err, ErrLocalPortConflict) {
			continue
		}
		return 0, nil, err
	}

	return 0, nil, fmt.Errorf("%w: mapping %s no remap port available in range %d-%d", ErrLocalPortConflict, mapping.ID, start, finish)
}

func (m *LocalBindManager) tryListen(port uint16) (net.Listener, error) {
	if _, ok := m.listeners[port]; ok {
		return nil, fmt.Errorf("%w: localhost port %d already assigned", ErrLocalPortConflict, port)
	}

	listener, err := m.listen("tcp", net.JoinHostPort(m.bindHost, strconv.Itoa(int(port))))
	if err != nil {
		if isAddrInUse(err) {
			return nil, fmt.Errorf("%w: localhost port %d unavailable", ErrLocalPortConflict, port)
		}
		return nil, fmt.Errorf("bind localhost port %d: %w", port, err)
	}
	return listener, nil
}

func isAddrInUse(err error) bool {
	if err == nil {
		return false
	}
	return strings.Contains(strings.ToLower(err.Error()), "address already in use")
}

func (m *LocalBindManager) Close() error {
	m.mu.Lock()
	defer m.mu.Unlock()

	for port, listener := range m.listeners {
		_ = listener.Close()
		delete(m.listeners, port)
	}
	for id := range m.boundsByMapping {
		delete(m.boundsByMapping, id)
	}
	for id := range m.requestedByMap {
		delete(m.requestedByMap, id)
	}
	m.conflicts = nil
	return nil
}
