package observability

import (
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/prometheus/client_golang/prometheus"
)

// Metrics owns the Prometheus collectors used by the API.
type Metrics struct {
	Registry       *prometheus.Registry
	RequestsTotal  *prometheus.CounterVec
	RequestLatency *prometheus.HistogramVec
	TasksCount     prometheus.Gauge
}

// NewMetrics creates Prometheus collectors on an isolated registry.
func NewMetrics() *Metrics {
	registry := prometheus.NewRegistry()
	metrics := &Metrics{
		Registry: registry,
		RequestsTotal: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: "requests_total",
			Help: "Total number of HTTP requests.",
		}, []string{"method", "path", "status"}),
		RequestLatency: prometheus.NewHistogramVec(prometheus.HistogramOpts{
			Name:    "request_latency_seconds",
			Help:    "HTTP request latency in seconds.",
			Buckets: prometheus.DefBuckets,
		}, []string{"method", "path", "status"}),
		TasksCount: prometheus.NewGauge(prometheus.GaugeOpts{
			Name: "tasks_count",
			Help: "Current number of tasks.",
		}),
	}

	registry.MustRegister(metrics.RequestsTotal, metrics.RequestLatency, metrics.TasksCount)
	return metrics
}

// GinMiddleware records request count and latency for Gin routes.
func (m *Metrics) GinMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		c.Next()

		path := c.FullPath()
		if path == "" {
			path = c.Request.URL.Path
		}
		status := strconv.Itoa(c.Writer.Status())
		m.RequestsTotal.WithLabelValues(c.Request.Method, path, status).Inc()
		m.RequestLatency.WithLabelValues(c.Request.Method, path, status).Observe(time.Since(start).Seconds())
	}
}

// SetTasksCount records the current number of tasks.
func (m *Metrics) SetTasksCount(count int64) {
	m.TasksCount.Set(float64(count))
}
