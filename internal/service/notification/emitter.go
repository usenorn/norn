package notification

import (
	"context"

	"github.com/google/uuid"

	"github.com/usenorn/norn/internal/entity"
	"github.com/usenorn/norn/internal/observability/logging"
	"github.com/usenorn/norn/internal/pkg/postgres"
	"github.com/usenorn/norn/internal/repository"
	"github.com/usenorn/norn/internal/service"
)

type emitter struct {
	events repository.NotificationEvent
	jobs   repository.JobProducer
}

func NewEmitter(
	events repository.NotificationEvent,
	jobs repository.JobProducer,
) service.NotificationEmitter {
	return &emitter{events: events, jobs: jobs}
}

func (e *emitter) Record(ctx context.Context, event entity.NotificationEvent) error {
	if err := e.events.Record(ctx, event); err != nil {
		return err
	}

	if event.BulkActionID != uuid.Nil {
		return nil
	}

	postgres.AfterCommit(ctx, func(ctx context.Context) {
		if err := e.jobs.EnqueueNotificationFanOut(ctx); err != nil {
			logging.From(ctx).WarnContext(
				ctx,
				"waking notification fan-out failed, so the scheduled sweep will carry this event",
				"error", err.Error(),
			)
		}
	})

	return nil
}
