package postgres

import (
	"context"
	"database/sql"
	"sync"
)

func (c *Client) Concurrently(
	ctx context.Context,
	limit int,
	reads ...func(context.Context) error,
) error {
	if _, ok := ctx.Value(txKey{}).(*sql.Tx); ok {
		limit = 1
	}

	ctx, cancel := context.WithCancelCause(ctx)
	defer cancel(nil)

	var running sync.WaitGroup

	slots := make(chan struct{}, limit)

	for _, read := range reads {
		slots <- struct{}{}

		if ctx.Err() != nil {
			break
		}

		running.Go(func() {
			defer func() { <-slots }()

			if err := read(ctx); err != nil {
				cancel(err)
			}
		})
	}

	running.Wait()

	return context.Cause(ctx)
}
