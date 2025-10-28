package http

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/gprudencio/rate-limiter/shared/ratelimiter/metrics"
)

func MetricsHandler(collector *metrics.MetricsCollector) gin.HandlerFunc {
	return func(c *gin.Context) {
		metricsData := collector.GetMetrics()
		c.JSON(http.StatusOK, metricsData)
	}
}
