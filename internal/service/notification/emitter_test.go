package notification_test

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
	"go.uber.org/mock/gomock"

	"github.com/usenorn/norn/internal/entity"
	jobqueuerepo "github.com/usenorn/norn/internal/repository/jobqueue"
	notificationeventrepo "github.com/usenorn/norn/internal/repository/notificationevent"
	notificationsvc "github.com/usenorn/norn/internal/service/notification"
)

func TestRecordingANotificationWakesItsDelivery(t *testing.T) {
	ctrl := gomock.NewController(t)
	events := notificationeventrepo.NewMockNotificationEvent(ctrl)
	jobs := jobqueuerepo.NewMockJobProducer(ctrl)

	events.EXPECT().Record(gomock.Any(), gomock.Any()).Return(nil)
	jobs.EXPECT().EnqueueNotificationFanOut(gomock.Any()).Return(errors.New("queue is away"))

	emitter := notificationsvc.NewEmitter(events, jobs)

	if err := emitter.Record(context.Background(), entity.NotificationEvent{}); err != nil {
		t.Fatalf("a queue that is away failed the change itself: %v", err)
	}
}

func TestABulkChangeDoesNotWakeDeliveryForEachIssue(t *testing.T) {
	ctrl := gomock.NewController(t)
	events := notificationeventrepo.NewMockNotificationEvent(ctrl)

	events.EXPECT().Record(gomock.Any(), gomock.Any()).Return(nil)

	emitter := notificationsvc.NewEmitter(events, jobqueuerepo.NewMockJobProducer(ctrl))

	if err := emitter.Record(
		context.Background(), entity.NotificationEvent{BulkActionID: uuid.New()},
	); err != nil {
		t.Fatalf("recording failed: %v", err)
	}
}
