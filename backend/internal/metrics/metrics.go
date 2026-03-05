package metrics

import (
	"net/http"
	"sync"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

// Metrics defines application-level observability metrics.
type Metrics struct {
	urlRedirectsTotal        *prometheus.CounterVec
	redirectRequestsTotal    *prometheus.CounterVec
	urlCreationTotal         prometheus.Counter
	redirectLatency          prometheus.Histogram
	cacheHitRatio            prometheus.Gauge
	cacheHitsTotal           prometheus.Counter
	cacheMissesTotal         prometheus.Counter
	dynamodbOperationLatency *prometheus.HistogramVec

	mu          sync.Mutex
	cacheHits   float64
	cacheMisses float64
}

func New() *Metrics {
	m := &Metrics{
		urlRedirectsTotal: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: "url_redirects_total",
			Help: "Total number of successful redirects by short code.",
		}, []string{"shortCode"}),
		redirectRequestsTotal: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: "redirect_requests_total",
			Help: "Total number of redirect requests by outcome.",
		}, []string{"outcome"}),
		urlCreationTotal: prometheus.NewCounter(prometheus.CounterOpts{
			Name: "url_creation_total",
			Help: "Total number of created short URLs.",
		}),
		redirectLatency: prometheus.NewHistogram(prometheus.HistogramOpts{
			Name:    "redirect_latency_histogram",
			Help:    "Latency distribution for redirect requests in seconds.",
			Buckets: prometheus.DefBuckets,
		}),
		cacheHitRatio: prometheus.NewGauge(prometheus.GaugeOpts{
			Name: "cache_hit_ratio",
			Help: "Current cache hit ratio derived from cache hits/misses.",
		}),
		cacheHitsTotal: prometheus.NewCounter(prometheus.CounterOpts{
			Name: "cache_hits_total",
			Help: "Total number of cache hits.",
		}),
		cacheMissesTotal: prometheus.NewCounter(prometheus.CounterOpts{
			Name: "cache_misses_total",
			Help: "Total number of cache misses.",
		}),
		dynamodbOperationLatency: prometheus.NewHistogramVec(prometheus.HistogramOpts{
			Name:    "dynamodb_operation_duration",
			Help:    "DynamoDB operation latency in seconds.",
			Buckets: prometheus.DefBuckets,
		}, []string{"operation"}),
	}

	prometheus.MustRegister(
		m.urlRedirectsTotal,
		m.redirectRequestsTotal,
		m.urlCreationTotal,
		m.redirectLatency,
		m.cacheHitRatio,
		m.cacheHitsTotal,
		m.cacheMissesTotal,
		m.dynamodbOperationLatency,
	)

	return m
}

func (m *Metrics) Handler() http.Handler {
	return promhttp.Handler()
}

func (m *Metrics) RecordURLCreated() {
	m.urlCreationTotal.Inc()
}

func (m *Metrics) RecordRedirect(shortCode string, latency time.Duration) {
	m.urlRedirectsTotal.WithLabelValues(shortCode).Inc()
	m.redirectRequestsTotal.WithLabelValues("success").Inc()
	m.redirectLatency.Observe(latency.Seconds())
}

func (m *Metrics) RecordRedirectOutcome(outcome string) {
	if outcome == "" {
		outcome = "unknown"
	}
	m.redirectRequestsTotal.WithLabelValues(outcome).Inc()
}

func (m *Metrics) RecordCacheHit() {
	m.cacheHitsTotal.Inc()
	m.mu.Lock()
	m.cacheHits++
	m.updateCacheRatioLocked()
	m.mu.Unlock()
}

func (m *Metrics) RecordCacheMiss() {
	m.cacheMissesTotal.Inc()
	m.mu.Lock()
	m.cacheMisses++
	m.updateCacheRatioLocked()
	m.mu.Unlock()
}

func (m *Metrics) ObserveDynamoDB(operation string, latency time.Duration) {
	m.dynamodbOperationLatency.WithLabelValues(operation).Observe(latency.Seconds())
}

func (m *Metrics) updateCacheRatioLocked() {
	total := m.cacheHits + m.cacheMisses
	if total == 0 {
		m.cacheHitRatio.Set(1)
		return
	}
	m.cacheHitRatio.Set(m.cacheHits / total)
}
