package webhook_test

import (
	"context"
	"testing"

	"go.uber.org/mock/gomock"

	"github.com/usenorn/norn/internal/entity"
	jobqueuerepo "github.com/usenorn/norn/internal/repository/jobqueue"
	webhookrepo "github.com/usenorn/norn/internal/repository/webhook"
	webhooksvc "github.com/usenorn/norn/internal/service/webhook"
)

func TestDeliveryIsWokenOnlyWhenAWebhookWaitsForTheEvent(t *testing.T) {
	for name, awaited := range map[string]bool{"subscribed": true, "nobody subscribed": false} {
		t.Run(name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			outbox := webhookrepo.NewMockWebhookOutbox(ctrl)
			jobs := jobqueuerepo.NewMockJobProducer(ctrl)
			woken := 0

			outbox.EXPECT().Record(gomock.Any(), gomock.Any()).Return(awaited, nil)
			jobs.EXPECT().EnqueueWebhookFanOut(gomock.Any()).
				DoAndReturn(func(context.Context) error {
					woken++

					return nil
				}).
				AnyTimes()

			if err := webhooksvc.NewEmitter(outbox, jobs).
				Emit(context.Background(), entity.WebhookOutboxEntry{Event: entity.WebhookIssueUpdated}); err != nil {
				t.Fatalf("Emit: %v", err)
			}

			if (woken == 1) != awaited {
				t.Errorf("woke delivery %d times, awaited %t", woken, awaited)
			}
		})
	}
}
