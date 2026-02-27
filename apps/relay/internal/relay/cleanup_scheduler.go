package relay

import (
	"context"
	"time"
)

type CleanupStats struct {
	EvictedWarmEntries int
	EvictedSessions    int
	EvictedStreams     int
}

type CleanupSchedulerConfig struct {
	Interval           time.Duration
	AbandonedStreamTTL time.Duration
}

type CleanupScheduler struct {
	config   CleanupSchedulerConfig
	sessions *SessionRegistry
	warmIdle *WarmIdleCache
	streams  *StreamRegistry
}

func NewCleanupScheduler(config CleanupSchedulerConfig, sessions *SessionRegistry, warmIdle *WarmIdleCache, streams *StreamRegistry) *CleanupScheduler {
	if config.Interval <= 0 {
		config.Interval = 30 * time.Second
	}
	if config.AbandonedStreamTTL <= 0 {
		config.AbandonedStreamTTL = 2 * time.Minute
	}

	return &CleanupScheduler{
		config:   config,
		sessions: sessions,
		warmIdle: warmIdle,
		streams:  streams,
	}
}

func (s *CleanupScheduler) Sweep() CleanupStats {
	stats := CleanupStats{}

	if s.warmIdle != nil {
		stats.EvictedWarmEntries = len(s.warmIdle.EvictExpired())
	}
	if s.sessions != nil {
		stats.EvictedSessions = len(s.sessions.EvictStale())
	}
	if s.streams != nil {
		stats.EvictedStreams = len(s.streams.EvictAbandoned(s.config.AbandonedStreamTTL))
	}

	return stats
}

func (s *CleanupScheduler) Run(ctx context.Context) {
	ticker := time.NewTicker(s.config.Interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			s.Sweep()
		}
	}
}
