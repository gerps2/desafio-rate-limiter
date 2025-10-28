package ratelimiter

import (
	"fmt"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/gprudencio/rate-limiter/shared/config"
	"github.com/gprudencio/rate-limiter/shared/logger"
	"github.com/gprudencio/rate-limiter/shared/ratelimiter"
	"github.com/gprudencio/rate-limiter/shared/ratelimiter/metrics"
)

type Middleware struct {
	limiter *ratelimiter.RateLimiter
	metrics *metrics.MetricsCollector
	config  *config.Config
	logger  logger.Logger
}

func NewMiddleware(limiter *ratelimiter.RateLimiter, metricsCollector *metrics.MetricsCollector, cfg *config.Config, log logger.Logger) *Middleware {
	return &Middleware{
		limiter: limiter,
		metrics: metricsCollector,
		config:  cfg,
		logger:  log,
	}
}

func (m *Middleware) Handle() gin.HandlerFunc {
	return func(c *gin.Context) {
		m.metrics.RecordRequest()

		identifier, identifierType := m.extractIdentifier(c)

		result, err := m.limiter.CheckLimit(identifier, identifierType)
		if err != nil {
			m.logger.Error("Rate limiter error: %v", err)
			c.JSON(http.StatusInternalServerError, gin.H{
				"message": "Internal server error",
			})
			c.Abort()
			return
		}

		if m.config.RateLimiter.HeadersEnabled {
			m.setRateLimitHeaders(c, result)
		}

		if !result.Allowed {
			m.metrics.RecordBlocked(identifier)
			m.logger.Warn("Rate limit exceeded for %s (%s)", identifier, identifierType)

			c.JSON(http.StatusTooManyRequests, gin.H{
				"message": "you have reached the maximum number of requests or actions allowed within a certain time frame",
			})
			c.Abort()
			return
		}

		m.metrics.RecordAllowed(identifier)
		c.Next()
	}
}

func (m *Middleware) extractIdentifier(c *gin.Context) (string, ratelimiter.IdentifierType) {
	token := c.GetHeader("API_KEY")
	if token != "" {
		return token, ratelimiter.IdentifierTypeToken
	}

	ip := m.extractIP(c)
	return ip, ratelimiter.IdentifierTypeIP
}

func (m *Middleware) extractIP(c *gin.Context) string {
	forwarded := c.GetHeader("X-Forwarded-For")
	if forwarded != "" {
		ips := strings.Split(forwarded, ",")
		return strings.TrimSpace(ips[0])
	}

	realIP := c.GetHeader("X-Real-IP")
	if realIP != "" {
		return realIP
	}

	return c.ClientIP()
}

func (m *Middleware) setRateLimitHeaders(c *gin.Context, result *ratelimiter.CheckLimitResult) {
	c.Header("X-RateLimit-Limit", fmt.Sprintf("%d", result.Limit))
	c.Header("X-RateLimit-Remaining", fmt.Sprintf("%d", result.Remaining))
	c.Header("X-RateLimit-Reset", fmt.Sprintf("%d", result.ResetAt.Unix()))

	if !result.Allowed && result.RetryAfter > 0 {
		c.Header("Retry-After", fmt.Sprintf("%d", result.RetryAfter))
	}
}
