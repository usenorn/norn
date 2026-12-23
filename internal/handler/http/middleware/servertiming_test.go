package middleware_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/usenorn/norn/internal/config"
	"github.com/usenorn/norn/internal/handler/http/middleware"
)

func served(cfg config.HTTP) *httptest.ResponseRecorder {
	recorder := httptest.NewRecorder()
	handler := middleware.AccessLog(middleware.ServerTiming(cfg)(
		http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte("ok")) }),
	))

	handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/v1/instance", nil))

	return recorder
}

func TestAResponseSaysWhatItCostWhenTimingIsOn(t *testing.T) {
	header := served(config.HTTP{ServerTiming: true}).Header().Get("Server-Timing")

	for _, metric := range []string{"app;dur=", "db;dur=", `statements;desc="0"`} {
		if !strings.Contains(header, metric) {
			t.Fatalf("Server-Timing is %q, missing %q", header, metric)
		}
	}
}

func TestTimingStaysOffUnlessConfigured(t *testing.T) {
	if header := served(config.HTTP{}).Header().Get("Server-Timing"); header != "" {
		t.Fatalf("Server-Timing %q was sent with the setting off; it tells any caller how the database is doing", header)
	}
}
