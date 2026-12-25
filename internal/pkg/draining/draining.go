package draining

import "context"

type signalKey struct{}

func Into(ctx, serving context.Context) context.Context {
	return context.WithValue(ctx, signalKey{}, serving)
}

func Until(ctx context.Context) (context.Context, context.CancelFunc) {
	bounded, cancel := context.WithCancel(ctx)

	serving, signalled := ctx.Value(signalKey{}).(context.Context)
	if !signalled {
		return bounded, cancel
	}

	release := context.AfterFunc(serving, cancel)

	return bounded, func() {
		release()
		cancel()
	}
}
