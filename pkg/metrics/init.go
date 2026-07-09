package metrics

import (
	"strconv"
	"sync"

	"github.com/prometheus/client_golang/prometheus"
)

type Config struct {
	Enabled bool
}

var (
	enabled bool
	once    sync.Once

	HTTPRequestsTotal = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "http_requests_total",
			Help: "Total number of HTTP requests.",
		},
		[]string{"method", "path", "status"},
	)

	HTTPRequestDurationSeconds = prometheus.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "http_request_duration_seconds",
			Help:    "HTTP request duration in seconds.",
			Buckets: prometheus.DefBuckets,
		},
		[]string{"method", "path", "status"},
	)

	GORMQueriesTotal = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "gorm_queries_total",
			Help: "Total number of GORM operations.",
		},
		[]string{"operation", "status"},
	)

	GORMQueryDurationSeconds = prometheus.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "gorm_query_duration_seconds",
			Help:    "GORM operation duration in seconds.",
			Buckets: prometheus.DefBuckets,
		},
		[]string{"operation", "status"},
	)
)

func Init(cfg Config) {
	enabled = cfg.Enabled
	if !enabled {
		return
	}

	once.Do(func() {
		prometheus.MustRegister(
			HTTPRequestsTotal,
			HTTPRequestDurationSeconds,
			GORMQueriesTotal,
			GORMQueryDurationSeconds,
		)
	})
}

func Enabled() bool {
	return enabled
}

func ObserveHTTPRequest(method, path string, status int, seconds float64) {
	if !enabled {
		return
	}

	statusLabel := strconv.Itoa(status)
	HTTPRequestsTotal.WithLabelValues(method, normalizePath(path), statusLabel).Inc()
	HTTPRequestDurationSeconds.WithLabelValues(method, normalizePath(path), statusLabel).Observe(seconds)
}

func normalizePath(path string) string {
	if path == "" {
		return "unknown"
	}

	return path
}
