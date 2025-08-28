package api

import (
	"email-send/internal/controller"
	"email-send/pkg/middleware"
	"github.com/gin-gonic/gin"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/collectors"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"net/http"
	"time"
)

// prometheusMetrics contains Prometheus metrics
type prometheusMetrics struct {
	Registry        *prometheus.Registry
	RequestsTotal   *prometheus.CounterVec
	RequestDuration *prometheus.HistogramVec
}

// SetupRouter configures API routes
func SetupRouter(
	registry *prometheus.Registry,
	authController *middleware.AuthController,
	loggerController *middleware.LoggerController,
	mailController *controller.MailController) *gin.Engine {

	// Configure Prometheus
	metrics := setupPrometheus(registry)
	gin.SetMode(gin.ReleaseMode)
	router := gin.New()

	router.Use(gin.Recovery())

	// Configure monitoring endpoints
	actuatorGroup := router.Group("/actuator")
	{
		actuatorGroup.GET("/health/readiness", func(c *gin.Context) { c.JSON(http.StatusOK, gin.H{"status": "UP"}) })
		actuatorGroup.GET("/health/liveness", func(c *gin.Context) { c.JSON(http.StatusOK, gin.H{"status": "UP"}) })
		actuatorGroup.GET("/prometheus", gin.WrapH(promhttp.HandlerFor(metrics.Registry, promhttp.HandlerOpts{})))
	}

	router.Use(loggerController.GinLogger)
	router.Use(prometheusMiddleware(metrics))
	router.Use(authController.BasicAuth)

	router.POST("/mail_send", mailController.SendUserMail) // POST /v1/users/thanks

	return router
}

// setupPrometheus configures Prometheus metrics
func setupPrometheus(registry *prometheus.Registry) *prometheusMetrics {

	httpRequestsTotal := prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "http_requests_total",
			Help: "Number of HTTP requests processed, labeled by status code and HTTP method.",
		},
		[]string{"code", "method", "endpoint"},
	)

	httpRequestDuration := prometheus.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "http_request_duration_seconds",
			Help:    "Duration of HTTP requests in seconds, labeled by status code and HTTP method.",
			Buckets: prometheus.DefBuckets,
		},
		[]string{"code", "method", "endpoint"},
	)

	registry.MustRegister(
		collectors.NewGoCollector(),
		collectors.NewProcessCollector(collectors.ProcessCollectorOpts{}),
		httpRequestsTotal,
		httpRequestDuration,
	)

	return &prometheusMetrics{
		Registry:        registry,
		RequestsTotal:   httpRequestsTotal,
		RequestDuration: httpRequestDuration,
	}
}

// prometheusMiddleware creates middleware for collecting Prometheus metrics
func prometheusMiddleware(metrics *prometheusMetrics) gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		c.Next()
		statusCode := c.Writer.Status()
		duration := time.Since(start).Seconds()
		metrics.RequestsTotal.WithLabelValues(http.StatusText(statusCode), c.Request.Method, c.FullPath()).Inc()
		metrics.RequestDuration.WithLabelValues(http.StatusText(statusCode), c.Request.Method, c.FullPath()).Observe(duration)
	}
}
