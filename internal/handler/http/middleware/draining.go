package middleware

import (
	"net/http"

	"github.com/usenorn/norn/internal/pkg/draining"
)

func EndWhenDraining(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx, release := draining.Until(r.Context())
		defer release()

		next.ServeHTTP(w, r.WithContext(ctx))
	})
}
