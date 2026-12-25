package middleware

import (
	"net/http"
	"strings"
	"time"

	"github.com/usenorn/norn/internal/observability/logging"
	"github.com/usenorn/norn/internal/observability/querystats"
)

type recordingWriter struct {
	http.ResponseWriter

	status int
	bytes  int
}

func (w *recordingWriter) Unwrap() http.ResponseWriter {
	return w.ResponseWriter
}

func (w *recordingWriter) WriteHeader(status int) {
	w.status = status
	w.ResponseWriter.WriteHeader(status)
}

func (w *recordingWriter) Write(payload []byte) (int, error) {
	written, err := w.ResponseWriter.Write(payload)
	w.bytes += written

	return written, err
}

var capabilityPaths = []string{"/v1/blobs/upload/", "/v1/blobs/download/"}

func loggedPath(path string) string {
	for _, prefix := range capabilityPaths {
		if strings.HasPrefix(path, prefix) {
			return prefix + logging.Redacted
		}
	}

	return path
}

func AccessLog(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		started := time.Now()
		recorder := &recordingWriter{ResponseWriter: w, status: http.StatusOK}
		ctx, queries := querystats.Into(r.Context())

		next.ServeHTTP(recorder, r.WithContext(ctx))

		logging.From(r.Context()).InfoContext(r.Context(), "request handled",
			"method", r.Method,
			"path", loggedPath(r.URL.Path),
			"status", recorder.status,
			"bytes", recorder.bytes,
			"duration_ms", time.Since(started).Milliseconds(),
			"sql_statements", queries.Statements(),
			"sql_ms", queries.Duration().Milliseconds(),
			"remote_ip", r.RemoteAddr,
		)
	})
}
