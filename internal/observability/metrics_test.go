package observability

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

func TestMetricsMiddlewareAndTasksCount(t *testing.T) {
	gin.SetMode(gin.TestMode)
	metrics := NewMetrics()
	metrics.SetTasksCount(3)

	router := gin.New()
	router.Use(metrics.GinMiddleware())
	router.GET("/ok", func(c *gin.Context) {
		c.String(http.StatusAccepted, "ok")
	})
	router.GET("/metrics", gin.WrapH(promhttp.HandlerFor(metrics.Registry, promhttp.HandlerOpts{})))

	router.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/ok", nil))
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/metrics", nil))

	body := recorder.Body.String()
	for _, metric := range []string{"requests_total", "request_latency_seconds", "tasks_count 3"} {
		if !strings.Contains(body, metric) {
			t.Fatalf("metrics body missing %q:\n%s", metric, body)
		}
	}
}
