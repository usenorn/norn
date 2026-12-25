package taskqueue

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"github.com/hibiken/asynq"
	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/trace"

	"github.com/usenorn/norn/internal/config"
	"github.com/usenorn/norn/internal/observability/logging"
	"github.com/usenorn/norn/internal/observability/tracing"
)

type Client struct {
	*asynq.Client
}

func (c *Client) EnqueueContext(
	ctx context.Context,
	task *asynq.Task,
	options ...asynq.Option,
) (*asynq.TaskInfo, error) {
	ctx, span, started := tracing.Beneath(
		ctx, "enqueue "+task.Type(), trace.WithSpanKind(trace.SpanKindProducer),
	)
	if !started {
		return c.Client.EnqueueContext(ctx, task, options...)
	}

	defer span.End()

	headers := propagation.MapCarrier{}
	tracing.Carry(ctx, headers)

	info, err := c.Client.EnqueueContext(
		ctx, asynq.NewTaskWithHeaders(task.Type(), task.Payload(), headers), options...,
	)
	if !errors.Is(err, asynq.ErrDuplicateTask) && !errors.Is(err, asynq.ErrTaskIDConflict) {
		tracing.Fail(span, err)
	}

	return info, err
}

type Inspector struct {
	*asynq.Inspector
}

type Server struct {
	shared      *asynq.Server
	interactive *asynq.Server
}

func redisOpt(cfg config.Asynq) asynq.RedisClientOpt {
	return asynq.RedisClientOpt{
		Addr:     cfg.Addr,
		Username: cfg.Username,
		Password: cfg.Password,
		DB:       cfg.DB,
	}
}

func NewClient(cfg config.Asynq) (*Client, func(), error) {
	client := asynq.NewClient(redisOpt(cfg))

	if err := client.Ping(); err != nil {
		_ = client.Close()

		return nil, nil, fmt.Errorf("ping task queue: %w", err)
	}

	cleanup := func() {
		_ = client.Close()
	}

	return &Client{Client: client}, cleanup, nil
}

func NewInspector(cfg config.Asynq) (*Inspector, func(), error) {
	inspector := asynq.NewInspector(redisOpt(cfg))

	if _, err := inspector.Queues(); err != nil {
		_ = inspector.Close()

		return nil, nil, fmt.Errorf("inspect task queues: %w", err)
	}

	cleanup := func() {
		_ = inspector.Close()
	}

	return &Inspector{Inspector: inspector}, cleanup, nil
}

func NewServer(cfg config.Asynq, logger *slog.Logger) *Server {
	serving := func(concurrency int, queues map[string]int) *asynq.Server {
		return asynq.NewServer(redisOpt(cfg), asynq.Config{
			Concurrency:     concurrency,
			Queues:          queues,
			ShutdownTimeout: cfg.ShutdownTimeout,
			Logger:          serverLogger{logger: logger},
			LogLevel:        asynq.InfoLevel,
			BaseContext: func() context.Context {
				return logging.Into(context.Background(), logger)
			},
		})
	}

	return &Server{
		shared:      serving(cfg.Concurrency, cfg.Queues),
		interactive: serving(cfg.InteractiveConcurrency, cfg.InteractiveQueues),
	}
}

func (s *Server) Start(handler asynq.Handler) error {
	if err := s.interactive.Start(handler); err != nil {
		return err
	}

	if err := s.shared.Start(handler); err != nil {
		s.interactive.Shutdown()

		return err
	}

	return nil
}

func (s *Server) Shutdown() {
	var stopping sync.WaitGroup

	for _, server := range []*asynq.Server{s.interactive, s.shared} {
		stopping.Go(server.Shutdown)
	}

	stopping.Wait()
}

type Scheduler struct {
	*asynq.Scheduler
}

func NewScheduler(cfg config.Asynq, logger *slog.Logger) *Scheduler {
	return &Scheduler{Scheduler: asynq.NewScheduler(redisOpt(cfg), &asynq.SchedulerOpts{
		Logger:   &serverLogger{logger: logger},
		LogLevel: asynq.InfoLevel,
		Location: time.UTC,
		PostEnqueueFunc: func(_ *asynq.TaskInfo, err error) {
			if err != nil && !errors.Is(err, asynq.ErrDuplicateTask) {
				logger.Error("scheduled task was not enqueued", "error", err)
			}
		},
	})}
}
