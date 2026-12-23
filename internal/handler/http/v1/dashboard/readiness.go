package dashboard

import (
	"context"

	"github.com/usenorn/norn/internal/observability/logging"
	api "github.com/usenorn/norn/pkg/http/v1/dashboard"
)

func (h *handler) GetReadiness(
	ctx context.Context,
	_ api.GetReadinessRequestObject,
) (api.GetReadinessResponseObject, error) {
	if err := h.readiness.Check(ctx); err != nil {
		logging.From(ctx).WarnContext(ctx, "server not ready", "error", err)

		return api.GetReadiness503JSONResponse{Status: api.ReadinessStatusUnavailable}, nil
	}

	return api.GetReadiness200JSONResponse{Status: api.ReadinessStatusReady}, nil
}
