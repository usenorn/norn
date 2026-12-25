package internal

import (
	"context"
	"io"
	"log/slog"
	"net"
	"net/http"
	"testing"
	"time"

	"go.uber.org/mock/gomock"

	"github.com/usenorn/norn/internal/config"
	"github.com/usenorn/norn/internal/entity"
	"github.com/usenorn/norn/internal/handler/http/middleware"
	"github.com/usenorn/norn/internal/service"
	licensingsvc "github.com/usenorn/norn/internal/service/licensing"
)

func freeAddress(t *testing.T) string {
	t.Helper()

	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listening failed: %v", err)
	}

	defer func() { _ = listener.Close() }()

	return listener.Addr().String()
}

func awaitServing(t *testing.T, address string) {
	t.Helper()

	for range 100 {
		if answer, err := http.Get("http://" + address + "/up"); err == nil {
			_ = answer.Body.Close()

			return
		}

		time.Sleep(10 * time.Millisecond)
	}

	t.Fatal("the server never came up")
}

func TestShutdownFinishesRequestsAndEndsStreams(t *testing.T) {
	licensing := licensingsvc.NewMockLicensing(gomock.NewController(t))
	licensing.EXPECT().Report().Return(service.LicenceReport{Status: entity.LicenceAbsent}).AnyTimes()

	working, streaming := make(chan struct{}), make(chan struct{})
	finish := make(chan struct{})

	mux := http.NewServeMux()
	mux.HandleFunc("GET /up", func(http.ResponseWriter, *http.Request) {})
	mux.HandleFunc("GET /work", func(w http.ResponseWriter, r *http.Request) {
		close(working)
		<-finish

		if r.Context().Err() != nil {
			w.WriteHeader(http.StatusInternalServerError)
		}
	})
	mux.Handle("GET /stream", middleware.EndWhenDraining(
		http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
			close(streaming)
			<-r.Context().Done()
		}),
	))

	address := freeAddress(t)
	app := NewApp(
		config.HTTP{Addr: address, ShutdownTimeout: 5 * time.Second},
		config.Observability{}, mux, nil, licensing,
		slog.New(slog.NewTextHandler(io.Discard, nil)),
	)

	ctx, stop := context.WithCancel(context.Background())
	defer stop()

	stopped := make(chan error, 1)
	go func() { stopped <- app.Run(ctx) }()

	awaitServing(t, address)

	statuses, ended := make(chan int, 1), make(chan struct{})

	go func() {
		answer, err := http.Get("http://" + address + "/work")
		if err != nil {
			statuses <- 0

			return
		}

		_ = answer.Body.Close()
		statuses <- answer.StatusCode
	}()

	go func() {
		defer close(ended)

		if answer, err := http.Get("http://" + address + "/stream"); err == nil {
			_ = answer.Body.Close()
		}
	}()

	<-working
	<-streaming
	stop()

	select {
	case <-ended:
	case <-time.After(2 * time.Second):
		t.Fatal("an open stream kept running while the server drained")
	}

	close(finish)

	if status := <-statuses; status != http.StatusOK {
		t.Fatalf("a request under way at shutdown answered %d, want 200", status)
	}

	if err := <-stopped; err != nil {
		t.Fatalf("the server did not drain cleanly: %v", err)
	}
}
