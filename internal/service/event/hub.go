package event

import (
	"sync"
	"sync/atomic"

	"github.com/google/uuid"

	"github.com/usenorn/norn/internal/entity"
)

type subscriber struct {
	accountID    uuid.UUID
	seen         entity.EventPosition
	subscription entity.EventSubscription
	scope        atomic.Pointer[entity.TeamScope]
	events       chan entity.Event
	refresh      chan struct{}
	done         chan struct{}
	closeOnce    sync.Once
}

func (s *subscriber) deliver(event entity.Event) bool {
	if !entity.EventPosition(event.ID).Follows(s.seen) {
		return true
	}

	s.seen = entity.EventPosition(event.ID)

	scope := s.scope.Load()

	if scope == nil {
		return true
	}

	if !event.Reaches(s.accountID, *scope) || !s.subscription.Wants(event) {
		return true
	}

	select {
	case s.events <- event:
		return true
	default:
		return false
	}
}

func (s *subscriber) rescope() {
	s.scope.Store(nil)

	select {
	case s.refresh <- struct{}{}:
	default:
	}
}

func (s *subscriber) close() {
	s.closeOnce.Do(func() {
		close(s.done)
		close(s.events)
	})
}

type hub struct {
	cursor      string
	subscribers map[*subscriber]struct{}
}

func (h *hub) fan(event entity.Event) {
	h.cursor = event.ID

	for target := range h.subscribers {
		if event.Kind.Rescopes() && event.AccountID == target.accountID {
			target.rescope()
		}

		if !target.deliver(event) {
			delete(h.subscribers, target)
			target.close()
		}
	}
}
