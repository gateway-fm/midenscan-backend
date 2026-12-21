// Package metrics provides lightweight Prometheus-based metrics, health checking,
// and a metrics HTTP server. It replaces the private golib/metrics dependency
// with only the prometheus/client_golang library (already in go.mod).
package metrics

import (
	"context"
	"fmt"
	"net/http"
	"sync"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"

	"github.com/gateway-fm/midenscan-backend/pkg/clog"
)

// ---------------------------------------------------------------------------
// Series — identifies a metric point (type + name + labels).
// ---------------------------------------------------------------------------

// SeriesType categorises the origin of a metric.
type SeriesType string

const (
	SeriesTypeAPIHandler SeriesType = "api_handler"
	SeriesTypeUseCase    SeriesType = "usecase"
)

// Series carries the series type and base name so callers can derive labels.
type Series struct {
	seriesType SeriesType
	name       string
}

// NewSeries creates a new Series descriptor.
func NewSeries(st SeriesType, name string) Series {
	return Series{seriesType: st, name: name}
}

type operationCtxKey struct{}

// WithOperation enriches the context with an operation label and returns a
// copy of the Series (so callers can later call Success / Error on it).
func (s Series) WithOperation(ctx context.Context, op string) (context.Context, Series) {
	return context.WithValue(ctx, operationCtxKey{}, op), s
}

// Success returns a metric ID that represents a successful outcome.
func (s Series) Success() string {
	return fmt.Sprintf("%s_%s_success", s.seriesType, s.name)
}

// Error returns a metric ID that represents a specific error outcome.
func (s Series) Error(label string) string {
	return fmt.Sprintf("%s_%s_error_%s", s.seriesType, s.name, label)
}

// ---------------------------------------------------------------------------
// Registry — thin wrapper around prometheus.Registry.
// ---------------------------------------------------------------------------

// Registry maintains named counters backed by Prometheus.
type Registry interface {
	Inc(metricID string)
}

type registry struct {
	namespace string
	subsystem string
	// mu guards counters and the lazy registration below: Inc is called concurrently
	// from request handlers and use cases.
	mu       sync.Mutex
	counters map[string]prometheus.Counter
	reg      *prometheus.Registry
}

// NewRegistry creates a new metrics registry.
func NewRegistry(subsystem, namespace string) Registry {
	return &registry{
		namespace: namespace,
		subsystem: subsystem,
		counters:  make(map[string]prometheus.Counter),
		reg:       prometheus.NewRegistry(),
	}
}

func (r *registry) Inc(metricID string) {
	r.mu.Lock()
	defer r.mu.Unlock()

	c, ok := r.counters[metricID]
	if !ok {
		c = prometheus.NewCounter(prometheus.CounterOpts{
			Namespace: r.namespace,
			Subsystem: r.subsystem,
			Name:      metricID,
		})
		r.reg.MustRegister(c)
		r.counters[metricID] = c
	}
	c.Inc()
}

// promRegistry exposes the underlying *prometheus.Registry for the metrics
// HTTP handler.
func (r *registry) promRegistry() *prometheus.Registry {
	return r.reg
}

// ---------------------------------------------------------------------------
// HealthChecker — simple ready / healthy state holder.
// ---------------------------------------------------------------------------

// HealthChecker tracks readiness and healthiness.
type HealthChecker struct {
	healthy bool
	ready   bool
	logger  clog.CLog
}

// NewHealthChecker creates a new HealthChecker.
func NewHealthChecker(logger clog.CLog) *HealthChecker {
	return &HealthChecker{logger: logger}
}

// SetHealthy sets the healthy flag.
func (hc *HealthChecker) SetHealthy(v bool) { hc.healthy = v }

// SetReady sets the ready flag.
func (hc *HealthChecker) SetReady(v bool) { hc.ready = v }

// IsHealthy reports whether the service is healthy.
func (hc *HealthChecker) IsHealthy() bool { return hc.healthy }

// IsReady reports whether the service is ready.
func (hc *HealthChecker) IsReady() bool { return hc.ready }

// ---------------------------------------------------------------------------
// Server — serves /metrics, /healthz, /readyz on a configurable address.
// ---------------------------------------------------------------------------

// Server exposes Prometheus metrics and health endpoints.
type Server struct {
	httpServer *http.Server
	logger     clog.CLog
}

// NewServer creates a metrics Server.
func NewServer(
	logger clog.CLog,
	reg Registry,
	hc *HealthChecker,
	addr string,
	_ time.Duration,
) Server {
	mux := http.NewServeMux()

	// Expose Prometheus metrics.
	if r, ok := reg.(*registry); ok {
		mux.Handle("/metrics", promhttp.HandlerFor(r.promRegistry(), promhttp.HandlerOpts{}))
	}

	// Health & readiness.
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, _ *http.Request) {
		if hc.IsHealthy() {
			w.WriteHeader(http.StatusOK)
			return
		}
		w.WriteHeader(http.StatusServiceUnavailable)
	})

	mux.HandleFunc("/readyz", func(w http.ResponseWriter, _ *http.Request) {
		if hc.IsReady() {
			w.WriteHeader(http.StatusOK)
			return
		}
		w.WriteHeader(http.StatusServiceUnavailable)
	})

	return Server{
		httpServer: &http.Server{
			Addr:              addr,
			Handler:           mux,
			ReadHeaderTimeout: 5 * time.Second,
		},
		logger: logger,
	}
}

// Start begins listening. It blocks until the server is shut down.
func (s Server) Start(ctx context.Context) {
	s.logger.InfoCtx(ctx, "starting metrics server on "+s.httpServer.Addr)

	if err := s.httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		s.logger.ErrorCtx(ctx, err, "metrics server error")
	}
}

// Stop gracefully shuts down the metrics server.
func (s Server) Stop(ctx context.Context) error {
	return s.httpServer.Shutdown(ctx)
}
