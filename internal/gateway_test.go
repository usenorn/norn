package internal

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"testing"
	"time"

	"go.uber.org/mock/gomock"

	"github.com/usenorn/norn/internal/config"
	"github.com/usenorn/norn/internal/service/previewproxy"
)

type servedGateway struct {
	working chan struct{}
	finish  chan struct{}
	status  chan int
	stopped chan error
	stop    context.CancelFunc
}

func startGateway(t *testing.T, patience time.Duration) servedGateway {
	t.Helper()

	proxies := previewproxy.NewMockPreviewProxy(gomock.NewController(t))
	proxies.EXPECT().Run(gomock.Any()).AnyTimes()

	served := servedGateway{
		working: make(chan struct{}), finish: make(chan struct{}),
		status: make(chan int, 1), stopped: make(chan error, 1),
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /up", func(http.ResponseWriter, *http.Request) {})
	mux.HandleFunc("GET /work", func(w http.ResponseWriter, r *http.Request) {
		close(served.working)
		<-served.finish

		if r.Context().Err() != nil {
			w.WriteHeader(http.StatusInternalServerError)
		}
	})

	address := freeAddress(t)
	gateway := NewGateway(
		config.Gateway{Listen: address, Server: "http://norn.test", Secret: "minted", ShutdownTimeout: patience},
		config.Previews{BaseDomain: "previews.test"},
		mux, proxies, slog.New(slog.NewTextHandler(io.Discard, nil)),
	)

	ctx, stop := context.WithCancel(context.Background())
	t.Cleanup(stop)

	served.stop = stop

	go func() { served.stopped <- gateway.Run(ctx) }()

	awaitServing(t, address)

	go func() {
		answer, err := http.Get("http://" + address + "/work")
		if err != nil {
			served.status <- 0

			return
		}

		_ = answer.Body.Close()
		served.status <- answer.StatusCode
	}()

	<-served.working

	return served
}

func TestAGatewayStoppingFinishesThePreviewsUnderWay(t *testing.T) {
	served := startGateway(t, 5*time.Second)
	served.stop()

	select {
	case err := <-served.stopped:
		t.Fatalf("the gateway stopped with a request under way: %v", err)
	case <-time.After(100 * time.Millisecond):
	}

	close(served.finish)

	if status := <-served.status; status != http.StatusOK {
		t.Fatalf("a request under way at shutdown answered %d, want 200", status)
	}

	if err := <-served.stopped; err != nil {
		t.Fatalf("the gateway did not drain cleanly: %v", err)
	}
}

func TestAGatewayThatHasToCutAPreviewShortSaysSo(t *testing.T) {
	served := startGateway(t, 50*time.Millisecond)
	defer close(served.finish)

	served.stop()

	if err := <-served.stopped; err == nil {
		t.Fatal("a forced drain was reported as a clean one")
	}

	select {
	case status := <-served.status:
		if status != 0 {
			t.Fatalf("the abandoned request answered %d", status)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("the abandoned request was left open")
	}
}
