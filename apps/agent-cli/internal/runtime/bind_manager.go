package runtime

import (
	"context"
	"fmt"
	"net"
	"sort"
	"strconv"
	"sync"
)

type listenFunc func(network, address string) (net.Listener, error)

type LocalBindManager struct {
	mu        sync.Mutex
	bindHost  string
	listen    listenFunc
	listeners map[uint16]net.Listener
}

func NewLocalBindManager() *LocalBindManager {
	return &LocalBindManager{
		bindHost:  "127.0.0.1",
		listen:    net.Listen,
		listeners: map[uint16]net.Listener{},
	}
}

func (m *LocalBindManager) ApplyMappings(_ context.Context, mappings []Mapping) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	desired := map[uint16]struct{}{}
	for _, mapping := range mappings {
		if mapping.LocalPort == 0 {
			continue
		}
		desired[mapping.LocalPort] = struct{}{}
	}

	ports := make([]int, 0, len(desired))
	for port := range desired {
		ports = append(ports, int(port))
	}
	sort.Ints(ports)

	for port, listener := range m.listeners {
		if _, ok := desired[port]; ok {
			continue
		}
		_ = listener.Close()
		delete(m.listeners, port)
	}

	for _, intPort := range ports {
		port := uint16(intPort)
		if _, ok := m.listeners[port]; ok {
			continue
		}
		listener, err := m.listen("tcp", net.JoinHostPort(m.bindHost, strconv.Itoa(int(port))))
		if err != nil {
			return fmt.Errorf("bind localhost port %d: %w", port, err)
		}
		m.listeners[port] = listener
	}

	return nil
}

func (m *LocalBindManager) Close() error {
	m.mu.Lock()
	defer m.mu.Unlock()

	for port, listener := range m.listeners {
		_ = listener.Close()
		delete(m.listeners, port)
	}
	return nil
}
