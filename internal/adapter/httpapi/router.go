package httpapi

import (
	"net/http"

	"github.com/emad/todo_app/internal/observability"
	"github.com/emad/todo_app/internal/usecase"
	"github.com/gin-gonic/gin"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

// NewRouter builds the Gin HTTP router.
func NewRouter(taskService *usecase.TaskService, metrics *observability.Metrics) *gin.Engine {
	gin.SetMode(gin.ReleaseMode)
	router := gin.New()
	router.Use(gin.Recovery(), observability.RequestIDMiddleware(), metrics.GinMiddleware())

	handler := NewTaskHandler(taskService, metrics)

	router.GET("/healthz", func(c *gin.Context) {
		writeSuccess(c, http.StatusOK, gin.H{"status": "ok"}, nil)
	})
	router.GET("/metrics", gin.WrapH(promhttp.HandlerFor(metrics.Registry, promhttp.HandlerOpts{})))
	router.POST("/tasks", handler.Create)
	router.GET("/tasks", handler.List)
	router.GET("/tasks/:id", handler.Get)
	router.PATCH("/tasks/:id", handler.Update)
	router.DELETE("/tasks/:id", handler.Delete)

	return router
}
