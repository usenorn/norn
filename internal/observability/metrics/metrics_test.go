package metrics_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/usenorn/norn/internal/observability/metrics"
)

type fixedPool struct{}

func (fixedPool) Usage() metrics.PoolUsage {
	return metrics.PoolUsage{Acquired: 3, Idle: 2, Max: 10}
}

func exposition(t *testing.T, registry *metrics.Registry) string {
	t.Helper()

	recorder := httptest.NewRecorder()
	registry.Handler().ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/metrics", nil))

	return recorder.Body.String()
}

func TestARequestIsReportedUnderItsRouteWithWhatItCost(t *testing.T) {
	registry := metrics.New(fixedPool{})

	registry.Observe(metrics.Request{
		Method:     http.MethodGet,
		Route:      "/v1/workspaces/{workspaceId}/issues",
		Status:     http.StatusOK,
		Elapsed:    40 * time.Millisecond,
		Database:   30 * time.Millisecond,
		Statements: 7,
	})

	body := exposition(t, registry)

	for _, line := range []string{
		`norn_http_request_duration_seconds_count{method="GET",route="/v1/workspaces/{workspaceId}/issues",status="200"} 1`,
		`norn_http_request_statements_sum{method="GET",route="/v1/workspaces/{workspaceId}/issues"} 7`,
		`norn_http_request_database_seconds_sum{method="GET",route="/v1/workspaces/{workspaceId}/issues"} 0.03`,
	} {
		if !strings.Contains(body, line) {
			t.Errorf("the exposition is missing %q", line)
		}
	}
}

func TestThePoolIsReadWhenScrapedNotWhenBuilt(t *testing.T) {
	body := exposition(t, metrics.New(fixedPool{}))

	for _, line := range []string{
		"norn_postgres_pool_acquired_connections 3",
		"norn_postgres_pool_idle_connections 2",
		"norn_postgres_pool_max_connections 10",
	} {
		if !strings.Contains(body, line) {
			t.Errorf("the exposition is missing %q", line)
		}
	}
}
