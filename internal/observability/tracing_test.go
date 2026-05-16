package observability

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestRequestIDMiddleware(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.Use(RequestIDMiddleware())
	router.GET("/", func(c *gin.Context) {
		if _, ok := c.Get("request_id"); !ok {
			t.Fatal("request_id was not set")
		}
		c.Status(http.StatusNoContent)
	})

	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/", nil)
	request.Header.Set(requestIDHeader, "request-1")
	router.ServeHTTP(recorder, request)

	if recorder.Header().Get(requestIDHeader) != "request-1" {
		t.Fatalf("request id header = %q", recorder.Header().Get(requestIDHeader))
	}
}
