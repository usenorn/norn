package middleware_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/usenorn/norn/internal/handler/http/middleware"
	"github.com/usenorn/norn/internal/observability/metrics"
)

type idlePool struct{}

func (idlePool) Usage() metrics.PoolUsage { return metrics.PoolUsage{} }

func TestAnInventedMethodDoesNotOpenASeriesOfItsOwn(t *testing.T) {
	registry := metrics.New(idlePool{})
	handler := middleware.Metrics(registry)(http.NotFoundHandler())

	for _, method := range []string{"AAAA1", "AAAA2", http.MethodGet} {
		handler.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(method, "/", nil))
	}

	scraped := httptest.NewRecorder()
	registry.Handler().ServeHTTP(scraped, httptest.NewRequest(http.MethodGet, "/metrics", nil))

	exposed := scraped.Body.String()

	if strings.Contains(exposed, "AAAA") {
		t.Error("a method a caller made up became a label; anybody could grow the registry without limit")
	}

	for _, label := range []string{`method="other"`, `method="GET"`} {
		if !strings.Contains(exposed, label) {
			t.Errorf("the registry is missing %s", label)
		}
	}
}
