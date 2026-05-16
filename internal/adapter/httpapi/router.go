package httpapi

import (
	"net/http"
	nethttpPprof "net/http/pprof"

	_ "github.com/emad/todo_app/docs"
	"github.com/emad/todo_app/internal/observability"
	"github.com/emad/todo_app/internal/usecase"
	"github.com/gin-gonic/gin"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

// NewRouter builds the Gin HTTP router.
func NewRouter(taskService *usecase.TaskService, metrics *observability.Metrics) *gin.Engine {
	return NewRouterWithOptions(taskService, metrics, RouterOptions{})
}

// RouterOptions controls optional development and diagnostic routes.
type RouterOptions struct {
	EnablePprof bool
}

// NewRouterWithOptions builds the Gin HTTP router with explicit optional routes.
func NewRouterWithOptions(taskService *usecase.TaskService, metrics *observability.Metrics, options RouterOptions) *gin.Engine {
	gin.SetMode(gin.ReleaseMode)
	router := gin.New()
	router.Use(gin.Recovery(), observability.RequestIDMiddleware(), metrics.GinMiddleware())

	handler := NewTaskHandler(taskService, metrics)

	router.GET("/healthz", Health)
	router.GET("/metrics", gin.WrapH(promhttp.HandlerFor(metrics.Registry, promhttp.HandlerOpts{})))
	if options.EnablePprof {
		registerPprofRoutes(router)
	}
	router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))
	router.POST("/tasks", handler.Create)
	router.GET("/tasks", handler.List)
	router.GET("/tasks/:id", handler.Get)
	router.PATCH("/tasks/:id", handler.Update)
	router.DELETE("/tasks/:id", handler.Delete)

	return router
}

// Health handles GET /healthz.
// @Summary Health check
// @Description Check whether the API process is reachable.
// @Tags health
// @Produce json
// @Success 200 {object} HealthEnvelope
// @Router /healthz [get]
func Health(c *gin.Context) {
	writeSuccess(c, http.StatusOK, HealthResponse{Status: "ok"}, nil)
}

func registerPprofRoutes(router *gin.Engine) {
	group := router.Group("/debug/pprof")
	group.GET("/", gin.WrapF(nethttpPprof.Index))
	group.GET("/cmdline", gin.WrapF(nethttpPprof.Cmdline))
	group.GET("/profile", gin.WrapF(nethttpPprof.Profile))
	group.POST("/symbol", gin.WrapF(nethttpPprof.Symbol))
	group.GET("/symbol", gin.WrapF(nethttpPprof.Symbol))
	group.GET("/trace", gin.WrapF(nethttpPprof.Trace))
	group.GET("/allocs", gin.WrapH(nethttpPprof.Handler("allocs")))
	group.GET("/block", gin.WrapH(nethttpPprof.Handler("block")))
	group.GET("/goroutine", gin.WrapH(nethttpPprof.Handler("goroutine")))
	group.GET("/heap", gin.WrapH(nethttpPprof.Handler("heap")))
	group.GET("/mutex", gin.WrapH(nethttpPprof.Handler("mutex")))
	group.GET("/threadcreate", gin.WrapH(nethttpPprof.Handler("threadcreate")))
}
