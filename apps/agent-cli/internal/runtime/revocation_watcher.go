package runtime

import (
	"context"
	"strings"

	controlbackend "github.com/remcode/l4-tunnel/packages/control-backend"
)

type RevocationAuditEvent struct {
	Topic  string
	Action string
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
			w.record(event.Topic, "start_drain")
		}
	}
}

func shouldDrainForTopic(topic string) bool {
	topic = strings.ToLower(strings.TrimSpace(topic))
	return topic == "token.revoke" || topic == "policy.change"
}

func (w *RevocationWatcher) record(topic, action string) {
	if w.Auditor == nil {
		return
	}
	w.Auditor.RecordRevocation(RevocationAuditEvent{Topic: topic, Action: action})
}
