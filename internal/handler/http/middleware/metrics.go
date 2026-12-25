package middleware

import (
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/usenorn/norn/internal/observability/metrics"
	"github.com/usenorn/norn/internal/observability/querystats"
)

const (
	unroutedPattern = "unrouted"
	otherMethod     = "other"
)

type statusWriter struct {
	http.ResponseWriter

	status int
}

func (w *statusWriter) Unwrap() http.ResponseWriter {
	return w.ResponseWriter
}

func (w *statusWriter) WriteHeader(status int) {
	w.status = status
	w.ResponseWriter.WriteHeader(status)
}

func routePattern(r *http.Request) string {
	routed := chi.RouteContext(r.Context())
	if routed == nil {
		return unroutedPattern
	}

	if pattern := routed.RoutePattern(); pattern != "" {
		return pattern
	}

	return unroutedPattern
}

func methodLabel(method string) string {
	switch method {
	case http.MethodGet, http.MethodHead, http.MethodPost, http.MethodPut, http.MethodPatch,
		http.MethodDelete, http.MethodOptions:
		return method
	default:
		return otherMethod
	}
}

func Metrics(registry *metrics.Registry) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			started := time.Now()
			recorder := &statusWriter{ResponseWriter: w, status: http.StatusOK}

			next.ServeHTTP(recorder, r)

			observed := metrics.Request{
				Method:  methodLabel(r.Method),
				Route:   routePattern(r),
				Status:  recorder.status,
				Elapsed: time.Since(started),
			}

			if queries, ok := querystats.From(r.Context()); ok {
				observed.Database = queries.Duration()
				observed.Statements = queries.Statements()
			}

			registry.Observe(observed)
		})
	}
}
