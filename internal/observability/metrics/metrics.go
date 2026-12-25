package metrics

import (
	"net/http"
	"strconv"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/collectors"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

const namespace = "norn"

var (
	durationBuckets  = []float64{0.005, 0.01, 0.025, 0.05, 0.1, 0.15, 0.25, 0.5, 1, 2.5, 5, 10}
	statementBuckets = []float64{0, 1, 2, 3, 5, 8, 10, 15, 25, 50, 100, 250}
)

type PoolUsage struct {
	Acquired int32
	Idle     int32
	Max      int32
}

type Pool interface {
	Usage() PoolUsage
}

type Request struct {
	Method     string
	Route      string
	Status     int
	Elapsed    time.Duration
	Database   time.Duration
	Statements int64
}

type Registry struct {
	registry   *prometheus.Registry
	requests   *prometheus.HistogramVec
	database   *prometheus.HistogramVec
	statements *prometheus.HistogramVec
}

func New(pool Pool) *Registry {
	registry := prometheus.NewRegistry()

	requests := prometheus.NewHistogramVec(prometheus.HistogramOpts{
		Namespace: namespace,
		Subsystem: "http",
		Name:      "request_duration_seconds",
		Help:      "Time to serve a request, by route.",
		Buckets:   durationBuckets,
	}, []string{"method", "route", "status"})

	database := prometheus.NewHistogramVec(prometheus.HistogramOpts{
		Namespace: namespace,
		Subsystem: "http",
		Name:      "request_database_seconds",
		Help:      "Time a request spent waiting on PostgreSQL, by route.",
		Buckets:   durationBuckets,
	}, []string{"method", "route"})

	statements := prometheus.NewHistogramVec(prometheus.HistogramOpts{
		Namespace: namespace,
		Subsystem: "http",
		Name:      "request_statements",
		Help:      "SQL statements a request issued, by route.",
		Buckets:   statementBuckets,
	}, []string{"method", "route"})

	registry.MustRegister(
		collectors.NewGoCollector(),
		collectors.NewProcessCollector(collectors.ProcessCollectorOpts{}),
		requests,
		database,
		statements,
		poolGauge("acquired", "Connections checked out of the PostgreSQL pool.", func() int32 { return pool.Usage().Acquired }),
		poolGauge("idle", "Connections idle in the PostgreSQL pool.", func() int32 { return pool.Usage().Idle }),
		poolGauge("max", "Size limit of the PostgreSQL pool.", func() int32 { return pool.Usage().Max }),
	)

	return &Registry{registry: registry, requests: requests, database: database, statements: statements}
}

func poolGauge(name, help string, read func() int32) prometheus.GaugeFunc {
	return prometheus.NewGaugeFunc(prometheus.GaugeOpts{
		Namespace: namespace,
		Subsystem: "postgres_pool",
		Name:      name + "_connections",
		Help:      help,
	}, func() float64 { return float64(read()) })
}

func (r *Registry) Observe(request Request) {
	r.requests.
		WithLabelValues(request.Method, request.Route, strconv.Itoa(request.Status)).
		Observe(request.Elapsed.Seconds())
	r.database.WithLabelValues(request.Method, request.Route).Observe(request.Database.Seconds())
	r.statements.WithLabelValues(request.Method, request.Route).Observe(float64(request.Statements))
}

func (r *Registry) Handler() http.Handler {
	return promhttp.HandlerFor(r.registry, promhttp.HandlerOpts{})
}
