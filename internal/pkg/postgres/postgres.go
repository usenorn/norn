package postgres

import (
	"context"
	"database/sql"
	"fmt"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5/multitracer"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"

	"github.com/usenorn/norn/internal/config"
	"github.com/usenorn/norn/internal/observability/metrics"
	"github.com/usenorn/norn/internal/observability/querystats"
	"github.com/usenorn/norn/internal/observability/tracing"
)

const (
	planCacheModeParam = "plan_cache_mode"
	customPlans        = "force_custom_plan"
	jitParam           = "jit"
	jitOff             = "off"
	workMemParam       = "work_mem"

	statementTimeoutParam       = "statement_timeout"
	lockTimeoutParam            = "lock_timeout"
	idleTransactionTimeoutParam = "idle_in_transaction_session_timeout"
)

type UnboundedClient struct {
	*Client
}

type Client struct {
	*sql.DB

	pool *pgxpool.Pool
}

func New(cfg config.Postgres) (*Client, func(), error) {
	poolConfig, err := pgxpool.ParseConfig(cfg.DSN)
	if err != nil {
		return nil, nil, fmt.Errorf("parse postgres dsn: %w", err)
	}

	poolConfig.MaxConns = cfg.MaxConns
	poolConfig.MinConns = cfg.MinConns
	poolConfig.MaxConnLifetime = cfg.MaxConnLifetime
	poolConfig.MaxConnIdleTime = cfg.MaxConnIdleTime
	poolConfig.ConnConfig.ConnectTimeout = cfg.ConnectTimeout
	poolConfig.ConnConfig.Tracer = multitracer.New(querystats.Tracer{}, tracing.Statements{})

	// Most list queries switch optional filters off with a boolean parameter. Under a cached
	// generic plan PostgreSQL cannot fold those switches away, so it picks one index for every
	// combination and filters the rest row by row; planning with the actual values lets each
	// execution use the index its filters name.
	poolConfig.ConnConfig.RuntimeParams[planCacheModeParam] = customPlans

	// Every query here is short, and PostgreSQL compiles a plan it expects to be expensive before
	// running it. A misjudged row count then spends a hundred milliseconds compiling a query that
	// takes one.
	poolConfig.ConnConfig.RuntimeParams[jitParam] = jitOff

	if cfg.WorkMem != "" {
		poolConfig.ConnConfig.RuntimeParams[workMemParam] = cfg.WorkMem
	}

	for param, limit := range map[string]time.Duration{
		statementTimeoutParam:       cfg.StatementTimeout,
		lockTimeoutParam:            cfg.LockTimeout,
		idleTransactionTimeoutParam: cfg.IdleTransactionTimeout,
	} {
		if limit > 0 {
			poolConfig.ConnConfig.RuntimeParams[param] = strconv.FormatInt(limit.Milliseconds(), 10)
		}
	}

	pool, err := pgxpool.NewWithConfig(context.Background(), poolConfig)
	if err != nil {
		return nil, nil, fmt.Errorf("create postgres pool: %w", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), cfg.ConnectTimeout)
	defer cancel()

	if err := pool.Ping(ctx); err != nil {
		pool.Close()

		return nil, nil, fmt.Errorf("ping postgres: %w", err)
	}

	db := stdlib.OpenDBFromPool(pool)

	client := &Client{DB: db, pool: pool}

	cleanup := func() {
		_ = db.Close()
		pool.Close()
	}

	return client, cleanup, nil
}

func NewUnbounded(cfg config.Postgres) (*UnboundedClient, func(), error) {
	cfg.StatementTimeout = 0
	cfg.LockTimeout = 0
	cfg.IdleTransactionTimeout = 0

	client, cleanup, err := New(cfg)
	if err != nil {
		return nil, nil, err
	}

	return &UnboundedClient{Client: client}, cleanup, nil
}

func (c *Client) Usage() metrics.PoolUsage {
	stat := c.pool.Stat()

	return metrics.PoolUsage{
		Acquired: stat.AcquiredConns(),
		Idle:     stat.IdleConns(),
		Max:      stat.MaxConns(),
	}
}
