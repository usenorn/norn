package middleware

import (
	"fmt"
	"net/http"
	"time"

	"github.com/usenorn/norn/internal/config"
	"github.com/usenorn/norn/internal/observability/querystats"
)

const serverTimingHeader = "Server-Timing"

type timingWriter struct {
	http.ResponseWriter

	started time.Time
	queries *querystats.Stats
	stamped bool
}

func (w *timingWriter) Unwrap() http.ResponseWriter {
	return w.ResponseWriter
}

func (w *timingWriter) stamp() {
	if w.stamped {
		return
	}

	w.stamped = true
	w.Header().Set(serverTimingHeader, fmt.Sprintf(
		`app;dur=%.1f, db;dur=%.1f, statements;desc="%d"`,
		milliseconds(time.Since(w.started)),
		milliseconds(w.queries.Duration()),
		w.queries.Statements(),
	))
}

func (w *timingWriter) WriteHeader(status int) {
	w.stamp()
	w.ResponseWriter.WriteHeader(status)
}

func (w *timingWriter) Write(payload []byte) (int, error) {
	w.stamp()

	return w.ResponseWriter.Write(payload)
}

func milliseconds(elapsed time.Duration) float64 {
	return float64(elapsed) / float64(time.Millisecond)
}

func ServerTiming(cfg config.HTTP) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		if !cfg.ServerTiming {
			return next
		}

		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			queries, ok := querystats.From(r.Context())
			if !ok {
				next.ServeHTTP(w, r)

				return
			}

			next.ServeHTTP(&timingWriter{ResponseWriter: w, started: time.Now(), queries: queries}, r)
		})
	}
}
