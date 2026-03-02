package allocator

import "time"

const (
	AliasReservedPrefix = 30
	PrefixPoolMin       = 31
	PrefixPoolMax       = 99

	WorktreeStatusActive   = "active"
	WorktreeStatusCooldown = "cooldown"
	WorktreeStatusFree     = "free"

	LeaseStatusActive   = "active"
	LeaseStatusInactive = "inactive"
)

const (
	CooldownHoldDuration = 5 * time.Minute
	HeartbeatInterval    = 10 * time.Second
	LeaseExpiryThreshold = 30 * time.Second
)
