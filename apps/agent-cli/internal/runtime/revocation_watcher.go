package runtime

import (
	"context"
	"strings"
	"time"

	controlbackend "github.com/un/portal/packages/control-backend"
)

type RevocationAuditEvent struct {
	SchemaVersion string
	Component     string
	Topic         string
	Action        string
	Outcome       string
	Reason        string
	Version       string
	At            time.Time
}

type RevocationAuditor interface {
	RecordRevocation(event RevocationAuditEvent)
}

type RevocationWatcher struct {
	Drainer *DrainController
	Auditor RevocationAuditor
}

func (w *RevocationWatcher) Run(ctx context.Context, events <-chan controlbackend.Event) {
	if w.Drainer == nil {
		w.Drainer = NewDrainController()
	}

	for {
		select {
		case <-ctx.Done():
			return
		case event, ok := <-events:
			if !ok {
				return
			}
			if !shouldDrainForTopic(event.Topic) {
				continue
			}
			w.Drainer.StartDrain()
			w.record(event, "start_drain")
		}
	}
}

func shouldDrainForTopic(topic string) bool {
	topic = strings.ToLower(strings.TrimSpace(topic))
	return topic == "token.revoke" || topic == "policy.change"
}

func (w *RevocationWatcher) record(event controlbackend.Event, action string) {
	if w.Auditor == nil {
		return
	}
	topic := strings.ToLower(strings.TrimSpace(event.Topic))
	w.Auditor.RecordRevocation(RevocationAuditEvent{
		SchemaVersion: "audit.event.v1",
		Component:     "runtime",
		Topic:         topic,
		Action:        action,
		Outcome:       "allow",
		Reason:        normalizeRuntimeAuditReason(topic),
		Version:       strings.TrimSpace(event.Version),
		At:            time.Now().UTC(),
	})
}

func normalizeRuntimeAuditReason(value string) string {
	value = strings.ToLower(strings.TrimSpace(value))
	if value == "" {
		return "none"
	}
	value = strings.ReplaceAll(value, " ", "_")
	return value
}
