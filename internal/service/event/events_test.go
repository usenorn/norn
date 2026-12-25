package event_test

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/google/uuid"
	"go.uber.org/mock/gomock"

	"github.com/usenorn/norn/internal/entity"
	eventstreamrepo "github.com/usenorn/norn/internal/repository/eventstream"
	"github.com/usenorn/norn/internal/service"
	authorizersvc "github.com/usenorn/norn/internal/service/authorizer"
	eventsvc "github.com/usenorn/norn/internal/service/event"
)

type harness struct {
	stream     *eventstreamrepo.MockEventStream
	authorizer *authorizersvc.MockAuthorizer
	service    service.Events

	workspaceID uuid.UUID
	accountID   uuid.UUID
	openTeam    uuid.UUID
	closedTeam  uuid.UUID

	published chan entity.Event
}

func newHarness(t *testing.T) *harness {
	t.Helper()

	ctrl := gomock.NewController(t)

	h := &harness{
		stream:      eventstreamrepo.NewMockEventStream(ctrl),
		authorizer:  authorizersvc.NewMockAuthorizer(ctrl),
		workspaceID: uuid.New(),
		accountID:   uuid.New(),
		openTeam:    uuid.New(),
		closedTeam:  uuid.New(),
		published:   make(chan entity.Event, 32),
	}

	h.service = eventsvc.New(h.stream, h.authorizer)

	h.stream.EXPECT().Latest(gomock.Any(), gomock.Any()).Return("0-0", nil).AnyTimes()
	h.scopedTo(h.openTeam)

	return h
}

func (h *harness) scopedTo(teams ...uuid.UUID) {
	h.authorizer.EXPECT().
		Decide(gomock.Any(), gomock.Any()).
		Return(entity.Decision{
			Actor: entity.Actor{AccountID: h.accountID, Kind: entity.ActorKindUser},
			Scope: entity.TeamScope{WorkspaceID: h.workspaceID, TeamIDs: teams},
		}, nil).
		AnyTimes()
}

func (h *harness) feed(events ...entity.Event) {
	batch := events
	h.stream.EXPECT().
		Read(gomock.Any(), gomock.Any(), gomock.Any()).
		DoAndReturn(func(ctx context.Context, _ uuid.UUID, _ map[uuid.UUID]string) ([]entity.Event, error) {
			if len(batch) == 0 {
				<-ctx.Done()

				return nil, ctx.Err()
			}

			sending := batch
			batch = nil

			return sending, nil
		}).
		AnyTimes()
}

func (h *harness) live() chan<- []entity.Event {
	batches := make(chan []entity.Event)

	h.stream.EXPECT().
		Read(gomock.Any(), gomock.Any(), gomock.Any()).
		DoAndReturn(func(ctx context.Context, _ uuid.UUID, _ map[uuid.UUID]string) ([]entity.Event, error) {
			select {
			case batch := <-batches:
				return batch, nil
			case <-ctx.Done():
				return nil, ctx.Err()
			}
		}).
		AnyTimes()

	return batches
}

func (h *harness) event(id string, team uuid.UUID) entity.Event {
	return entity.Event{
		ID:          id,
		WorkspaceID: h.workspaceID,
		Kind:        entity.EventIssueUpdated,
		TeamID:      team,
		IssueID:     uuid.New(),
	}
}

func (h *harness) subscribe(t *testing.T) *service.Subscription {
	t.Helper()

	subscription, err := h.service.Subscribe(context.Background(), service.SubscribeInput{
		WorkspaceID:  h.workspaceID,
		Subscription: entity.EventSubscription{Topics: []entity.EventTopic{entity.EventTopicWorkspace}},
	})
	if err != nil {
		t.Fatalf("subscribing failed: %v", err)
	}

	t.Cleanup(subscription.Close)

	return subscription
}

func waitFor(t *testing.T, events <-chan entity.Event) (entity.Event, bool) {
	t.Helper()

	select {
	case event, open := <-events:
		return event, open
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for an event")

		return entity.Event{}, false
	}
}

func TestAChangeOnAVisibleTeamReachesTheSubscriber(t *testing.T) {
	h := newHarness(t)
	h.feed(h.event("1-0", h.openTeam))

	subscription := h.subscribe(t)

	event, _ := waitFor(t, subscription.Events)

	if event.ID != "1-0" {
		t.Fatalf("received %q, want the published event", event.ID)
	}
}

func TestAChangeOnATeamTheSubscriberCannotSeeIsNeverDelivered(t *testing.T) {
	h := newHarness(t)
	h.feed(h.event("1-0", h.closedTeam), h.event("1-1", h.openTeam))

	subscription := h.subscribe(t)

	event, _ := waitFor(t, subscription.Events)

	if event.ID == "1-0" {
		t.Fatal(
			"an event for a team outside the subscriber's scope was delivered. This is the one " +
				"guarantee a push channel has to hold: it reads every workspace's changes and is " +
				"the only thing standing between them and somebody who cannot open them.",
		)
	}

	if event.ID != "1-1" {
		t.Fatalf("received %q, want the permitted event", event.ID)
	}
}

func TestAnEventAddressedToSomebodyElseIsNeverDelivered(t *testing.T) {
	h := newHarness(t)

	addressed := h.event("1-0", h.openTeam)
	addressed.Kind = entity.EventNotificationArrived
	addressed.AccountID = uuid.New()

	h.feed(addressed, h.event("1-1", h.openTeam))

	subscription := h.subscribe(t)

	event, _ := waitFor(t, subscription.Events)

	if event.ID != "1-1" {
		t.Fatalf(
			"received %q. A notification carries the account it is for, and a wide team scope "+
				"must not turn somebody else's inbox into yours.",
			event.ID,
		)
	}
}

func TestAMembershipChangeStopsDeliveryUntilTheScopeIsResolvedAgain(t *testing.T) {
	h := newHarness(t)

	membership := h.event("1-0", uuid.Nil)
	membership.Kind = entity.EventMembershipChanged
	membership.AccountID = h.accountID

	h.feed(membership, h.event("1-1", h.openTeam))

	subscription := h.subscribe(t)

	select {
	case event := <-subscription.Events:
		t.Fatalf(
			"event %q was delivered while the scope was being re-resolved. A membership change "+
				"can only narrow what somebody may see, so the gap has to fail closed rather than "+
				"keep using the scope that change just invalidated.",
			event.ID,
		)
	case <-time.After(200 * time.Millisecond):
	}
}

func TestAStalledSubscriberIsClosedRatherThanBufferedForever(t *testing.T) {
	h := newHarness(t)

	flood := make([]entity.Event, 0, entity.EventSubscriberBuffer*2)
	for i := range cap(flood) {
		flood = append(flood, h.event(fmt.Sprintf("%d-0", i+1), h.openTeam))
	}

	h.feed(flood...)

	subscription := h.subscribe(t)

	time.Sleep(300 * time.Millisecond)

	for read := 0; read <= entity.EventSubscriberBuffer; read++ {
		select {
		case _, open := <-subscription.Events:
			if !open {
				return
			}
		case <-time.After(time.Second):
			t.Fatal("draining a closed subscriber blocked")
		}
	}

	t.Fatal(
		"a subscriber that never drained was still connected after twice its buffer was " +
			"published. Waiting for it would let one stalled reader hold up every other " +
			"reader on the workspace.",
	)
}

func TestOneStalledSubscriberDoesNotStarveAHealthyOne(t *testing.T) {
	h := newHarness(t)
	batches := h.live()

	stalled := h.subscribe(t)
	healthy := h.subscribe(t)

	received := make(chan entity.Event)

	go func() {
		defer close(received)

		for event := range healthy.Events {
			received <- event
		}
	}()

	total := entity.EventSubscriberBuffer * 2

	for sent := range total {
		batches <- []entity.Event{h.event(fmt.Sprintf("%d-0", sent+1), h.openTeam)}

		select {
		case _, open := <-received:
			if !open {
				t.Fatalf(
					"the healthy subscriber was closed after %d of %d events. Dropping a reader "+
						"that never drained must not cost the reader beside it anything.",
					sent, total,
				)
			}
		case <-time.After(2 * time.Second):
			t.Fatalf("the healthy subscriber stalled behind one that never drained at event %d", sent+1)
		}
	}

	for read := 0; read <= entity.EventSubscriberBuffer; read++ {
		select {
		case _, open := <-stalled.Events:
			if !open {
				return
			}
		case <-time.After(time.Second):
			t.Fatal("draining the stalled subscriber blocked")
		}
	}

	t.Fatal("the subscriber that never drained was still connected after twice its buffer was published")
}

func TestResumingPastTheWindowReportsALapseRatherThanAPartialReplay(t *testing.T) {
	h := newHarness(t)
	h.feed()

	h.stream.EXPECT().
		Since(gomock.Any(), gomock.Any(), "1-0").
		Return(nil, entity.ErrEventStreamLapsed)

	subscription, err := h.service.Subscribe(context.Background(), service.SubscribeInput{
		WorkspaceID: h.workspaceID,
		Cursor:      "1-0",
	})
	if err != nil {
		t.Fatalf("subscribing failed: %v", err)
	}

	t.Cleanup(subscription.Close)

	if !subscription.Lapsed {
		t.Fatal(
			"a cursor older than the stream window was not reported as lapsed. XRANGE returns " +
				"rows from a trimmed id without complaint, so the client would treat a partial " +
				"replay as a complete one and never learn what it missed.",
		)
	}
}

func TestAResumedSubscriberOnlyReceivesMissedEventsItMaySee(t *testing.T) {
	h := newHarness(t)
	h.feed()

	h.stream.EXPECT().
		Since(gomock.Any(), gomock.Any(), "1-0").
		Return([]entity.Event{
			h.event("1-1", h.closedTeam),
			h.event("1-2", h.openTeam),
		}, nil)

	subscription, err := h.service.Subscribe(context.Background(), service.SubscribeInput{
		WorkspaceID: h.workspaceID,
		Cursor:      "1-0",
	})
	if err != nil {
		t.Fatalf("subscribing failed: %v", err)
	}

	t.Cleanup(subscription.Close)

	if len(subscription.Missed) != 1 || subscription.Missed[0].ID != "1-2" {
		t.Fatalf(
			"catch-up returned %d events. Replay reads the same stream the live tail does, so it "+
				"needs the same permission check; skipping it would make reconnection the way to "+
				"see a private team's work.",
			len(subscription.Missed),
		)
	}
}

func TestEveryWatchedWorkspaceSharesOneRead(t *testing.T) {
	h := newHarness(t)
	other := uuid.New()

	asked := make(chan map[uuid.UUID]string)
	answers := make(chan []entity.Event)
	woken := make(chan struct{}, 1)

	h.stream.EXPECT().Read(gomock.Any(), gomock.Any(), gomock.Any()).
		DoAndReturn(func(_ context.Context, _ uuid.UUID, cursors map[uuid.UUID]string) ([]entity.Event, error) {
			asked <- cursors

			return <-answers, nil
		}).AnyTimes()
	h.stream.EXPECT().Wake(gomock.Any(), gomock.Any()).
		DoAndReturn(func(context.Context, uuid.UUID) error {
			woken <- struct{}{}

			return nil
		})

	h.subscribe(t)

	if first := <-asked; len(first) != 1 {
		t.Fatalf("the first read covered %d workspaces, want 1", len(first))
	}

	joined, err := h.service.Subscribe(context.Background(), service.SubscribeInput{
		WorkspaceID:  other,
		Subscription: entity.EventSubscription{Topics: []entity.EventTopic{entity.EventTopicWorkspace}},
	})
	if err != nil {
		t.Fatalf("subscribing failed: %v", err)
	}

	t.Cleanup(joined.Close)

	<-woken
	answers <- nil

	if second := <-asked; len(second) != 2 {
		t.Fatalf("the next read covered %d workspaces, want both", len(second))
	}

	published := h.event("1-0", h.openTeam)
	published.WorkspaceID = other
	answers <- []entity.Event{published}

	if event, _ := waitFor(t, joined.Events); event.ID != "1-0" {
		t.Fatalf("received %q, want the second workspace's event", event.ID)
	}
}

func TestAnEventBetweenCatchingUpAndJoiningIsStillDelivered(t *testing.T) {
	h := newHarness(t)
	published := h.event("5-0", h.openTeam)
	woken := make(chan struct{})

	h.stream.EXPECT().Read(gomock.Any(), gomock.Any(), gomock.Any()).
		DoAndReturn(func(_ context.Context, _ uuid.UUID, cursors map[uuid.UUID]string) ([]entity.Event, error) {
			if cursors[h.workspaceID] == published.ID {
				<-woken

				return nil, nil
			}

			return []entity.Event{published}, nil
		}).AnyTimes()
	h.stream.EXPECT().Wake(gomock.Any(), gomock.Any()).
		DoAndReturn(func(context.Context, uuid.UUID) error {
			close(woken)

			return nil
		})

	early := h.subscribe(t)
	waitFor(t, early.Events)

	late := h.subscribe(t)

	if event, _ := waitFor(t, late.Events); event.ID != published.ID {
		t.Fatalf("received %q, want the event published while joining", event.ID)
	}

	select {
	case event := <-early.Events:
		t.Fatalf("event %q was delivered twice to a subscriber that already had it", event.ID)
	case <-time.After(100 * time.Millisecond):
	}
}
