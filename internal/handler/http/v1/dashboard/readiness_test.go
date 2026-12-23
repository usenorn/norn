package dashboard

import (
	"context"
	"errors"
	"testing"

	"go.uber.org/mock/gomock"

	readinesssvc "github.com/usenorn/norn/internal/service/readiness"
	api "github.com/usenorn/norn/pkg/http/v1/dashboard"
)

func TestReadinessFollowsTheStores(t *testing.T) {
	readiness := readinesssvc.NewMockReadiness(gomock.NewController(t))
	edge := &handler{readiness: readiness}

	gomock.InOrder(
		readiness.EXPECT().Check(gomock.Any()).Return(nil),
		readiness.EXPECT().Check(gomock.Any()).Return(errors.New("postgres is away")),
	)

	up, err := edge.GetReadiness(context.Background(), api.GetReadinessRequestObject{})
	if _, ok := up.(api.GetReadiness200JSONResponse); !ok || err != nil {
		t.Fatalf("with both stores up the answer was %T (%v), want 200", up, err)
	}

	down, err := edge.GetReadiness(context.Background(), api.GetReadinessRequestObject{})
	if _, ok := down.(api.GetReadiness503JSONResponse); !ok || err != nil {
		t.Fatalf("with a store away the answer was %T (%v), want 503", down, err)
	}
}
