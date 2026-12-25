package gatewayrouter_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"testing/synctest"

	"go.uber.org/mock/gomock"

	"github.com/usenorn/norn/internal/config"
	"github.com/usenorn/norn/internal/entity"
	"github.com/usenorn/norn/internal/handler/http/gatewayrouter"
	"github.com/usenorn/norn/internal/handler/http/preview"
	"github.com/usenorn/norn/internal/handler/http/previewtunnel"
	"github.com/usenorn/norn/internal/observability/tracing"
	"github.com/usenorn/norn/internal/pkg/draining"
	"github.com/usenorn/norn/internal/service/previewproxy"
)

func TestOnlyAnEventStreamIsCutShortByADrain(t *testing.T) {
	for accept, cut := range map[string]bool{"text/event-stream": true, "text/html": false} {
		t.Run(accept, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				previews := config.Previews{BaseDomain: "previews.test"}
				proxies := previewproxy.NewMockPreviewProxy(gomock.NewController(t))
				serving, drain := context.WithCancel(t.Context())
				finish := make(chan struct{})
				ended := false

				proxies.EXPECT().Route(gomock.Any(), gomock.Any()).DoAndReturn(
					func(ctx context.Context, _ entity.PreviewAsk) (entity.PreviewReply, error) {
						select {
						case <-ctx.Done():
							ended = true
						case <-finish:
						}

						return entity.PreviewReply{}, nil
					},
				)

				router := gatewayrouter.New(
					tracing.Off(), config.Gateway{}, config.HTTP{}, previews,
					preview.New(proxies, previews, config.Gateway{}), previewtunnel.New(proxies, config.Gateway{}),
				)

				request := httptest.NewRequest(http.MethodGet, "http://app.previews.test/", nil)
				request.Header.Set("Accept", accept)

				go router.ServeHTTP(
					httptest.NewRecorder(),
					request.WithContext(draining.Into(context.WithoutCancel(t.Context()), serving)),
				)

				synctest.Wait()
				drain()
				synctest.Wait()

				if ended != cut {
					t.Errorf("the request was cut short: %t, want %t", ended, cut)
				}

				close(finish)
				synctest.Wait()
			})
		})
	}
}
