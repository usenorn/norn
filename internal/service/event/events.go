package event

import (
	"context"
	"errors"
	"sync"
	"time"

	"github.com/google/uuid"

	"github.com/usenorn/norn/internal/entity"
	"github.com/usenorn/norn/internal/observability/logging"
	"github.com/usenorn/norn/internal/repository"
	"github.com/usenorn/norn/internal/service"
)

type eventsService struct {
	stream     repository.EventStream
	authorizer service.Authorizer

	readerID uuid.UUID

	mu      sync.Mutex
	hubs    map[uuid.UUID]*hub
	reading bool
}

func New(stream repository.EventStream, authorizer service.Authorizer) service.Events {
	return &eventsService{
		stream:     stream,
		authorizer: authorizer,
		readerID:   uuid.New(),
		hubs:       map[uuid.UUID]*hub{},
	}
}

func (s *eventsService) Publish(ctx context.Context, event entity.Event) {
	if err := s.stream.Publish(ctx, event); err != nil {
		logging.From(ctx).ErrorContext(
			ctx,
			"publishing a change to subscribers failed",
			"workspace_id", event.WorkspaceID.String(),
			"kind", string(event.Kind),
			"error", err.Error(),
		)
	}
}

func (s *eventsService) Subscribe(
	ctx context.Context,
	input service.SubscribeInput,
) (*service.Subscription, error) {
	decision, err := s.authorizer.Decide(ctx, entity.AccessRequest{
		Resource:    entity.ResourceIssue,
		Action:      entity.ActionRead,
		WorkspaceID: input.WorkspaceID,
		Scoped:      true,
	})
	if err != nil {
		return nil, err
	}

	missed, lapsed, cursor, err := s.catchUp(ctx, input, decision)
	if err != nil {
		return nil, err
	}

	target := &subscriber{
		accountID:    decision.Actor.AccountID,
		seen:         entity.EventPosition(cursor),
		subscription: input.Subscription,
		events:       make(chan entity.Event, entity.EventSubscriberBuffer),
		refresh:      make(chan struct{}, 1),
		done:         make(chan struct{}),
	}

	scope := decision.Scope
	target.scope.Store(&scope)

	s.join(context.WithoutCancel(ctx), input.WorkspaceID, cursor, target)

	go s.rescope(context.WithoutCancel(ctx), input.WorkspaceID, target)

	return &service.Subscription{
		Events: target.events,
		Missed: missed,
		Lapsed: lapsed,
		Close:  func() { s.leave(input.WorkspaceID, target) },
	}, nil
}

func (s *eventsService) catchUp(
	ctx context.Context,
	input service.SubscribeInput,
	decision entity.Decision,
) ([]entity.Event, bool, string, error) {
	latest, err := s.stream.Latest(ctx, input.WorkspaceID)
	if err != nil {
		return nil, false, "", err
	}

	if input.Cursor == "" {
		return nil, false, latest, nil
	}

	missed, err := s.stream.Since(ctx, input.WorkspaceID, input.Cursor)
	if err != nil {
		if errors.Is(err, entity.ErrEventStreamLapsed) {
			return nil, true, latest, nil
		}

		return nil, false, "", err
	}

	permitted := make([]entity.Event, 0, len(missed))

	for _, event := range missed {
		if event.Reaches(decision.Actor.AccountID, decision.Scope) &&
			input.Subscription.Wants(event) {
			permitted = append(permitted, event)
		}
	}

	cursor := input.Cursor
	if len(missed) > 0 {
		cursor = missed[len(missed)-1].ID
	}

	return permitted, false, cursor, nil
}

func (s *eventsService) rescope(ctx context.Context, workspaceID uuid.UUID, target *subscriber) {
	refresh := time.NewTicker(entity.EventScopeRefresh)
	defer refresh.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-target.done:
			return
		case <-target.refresh:
		case <-refresh.C:
		}

		decision, err := s.authorizer.Decide(ctx, entity.AccessRequest{
			Resource:    entity.ResourceIssue,
			Action:      entity.ActionRead,
			WorkspaceID: workspaceID,
			Scoped:      true,
		})
		if err != nil {
			logging.From(ctx).WarnContext(
				ctx,
				"re-resolving a subscriber's team scope failed",
				"workspace_id", workspaceID.String(),
				"error", err.Error(),
			)

			continue
		}

		scope := decision.Scope
		target.scope.Store(&scope)
	}
}

func (s *eventsService) join(
	ctx context.Context,
	workspaceID uuid.UUID,
	cursor string,
	target *subscriber,
) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if existing, watched := s.hubs[workspaceID]; watched {
		existing.subscribers[target] = struct{}{}

		if entity.EventPosition(existing.cursor).Follows(target.seen) {
			existing.cursor = cursor

			go s.wake(ctx)
		}

		return
	}

	s.hubs[workspaceID] = &hub{
		cursor:      cursor,
		subscribers: map[*subscriber]struct{}{target: {}},
	}

	if !s.reading {
		s.reading = true

		go s.read(ctx)

		return
	}

	go s.wake(ctx)
}

func (s *eventsService) leave(workspaceID uuid.UUID, target *subscriber) {
	s.mu.Lock()
	defer s.mu.Unlock()

	target.close()

	watched, present := s.hubs[workspaceID]
	if !present {
		return
	}

	delete(watched.subscribers, target)

	if len(watched.subscribers) == 0 {
		delete(s.hubs, workspaceID)
	}
}

func (s *eventsService) wake(ctx context.Context) {
	if err := s.stream.Wake(ctx, s.readerID); err != nil {
		logging.From(ctx).ErrorContext(
			ctx,
			"waking the event reader for a new workspace failed, so its changes start late",
			"error", err.Error(),
		)
	}
}

func (s *eventsService) cursors() map[uuid.UUID]string {
	s.mu.Lock()
	defer s.mu.Unlock()

	if len(s.hubs) == 0 {
		s.reading = false

		return nil
	}

	held := make(map[uuid.UUID]string, len(s.hubs))

	for workspaceID, watched := range s.hubs {
		held[workspaceID] = watched.cursor
	}

	return held
}

func (s *eventsService) read(ctx context.Context) {
	for {
		cursors := s.cursors()
		if cursors == nil {
			return
		}

		events, err := s.stream.Read(ctx, s.readerID, cursors)
		if err != nil {
			logging.From(ctx).ErrorContext(
				ctx,
				"reading the workspace event streams failed",
				"workspaces", len(cursors),
				"error", err.Error(),
			)

			time.Sleep(entity.EventRetryDelay)

			continue
		}

		s.fan(events, cursors)
	}
}

func (s *eventsService) fan(events []entity.Event, asked map[uuid.UUID]string) {
	s.mu.Lock()
	defer s.mu.Unlock()

	for _, event := range events {
		watched, present := s.hubs[event.WorkspaceID]
		if !present || watched.cursor != asked[event.WorkspaceID] {
			continue
		}

		watched.fan(event)
		asked[event.WorkspaceID] = event.ID
	}
}
