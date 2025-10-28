package ratelimiter

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/gprudencio/rate-limiter/shared/config"
	"github.com/gprudencio/rate-limiter/shared/logger"
	"github.com/gprudencio/rate-limiter/shared/ratelimiter"
	"github.com/gprudencio/rate-limiter/shared/ratelimiter/algorithms"
	"github.com/gprudencio/rate-limiter/shared/ratelimiter/metrics"
	"github.com/gprudencio/rate-limiter/shared/ratelimiter/storage"
	"github.com/stretchr/testify/assert"
)

func setupTestMiddleware() (*Middleware, *gin.Engine) {
	gin.SetMode(gin.TestMode)

	store := storage.NewInMemoryStorage()
	algo := algorithms.NewFixedWindowAlgorithm()
	cfg := &config.Config{
		RateLimiter: config.RateLimiterConfig{
			IPLimit:           3,
			TokenDefaultLimit: 5,
			BlockDuration:     1,
			HeadersEnabled:    true,
		},
	}
	log := logger.New()
	metricsCollector := metrics.NewMetricsCollector()

	limiter := ratelimiter.NewRateLimiter(store, algo, cfg, log)
	middleware := NewMiddleware(limiter, metricsCollector, cfg, log)

	router := gin.New()
	router.Use(middleware.Handle())
	router.GET("/test", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"message": "success"})
	})

	return middleware, router
}

func TestMiddleware_AllowedRequest(t *testing.T) {
	_, router := setupTestMiddleware()

	req := httptest.NewRequest("GET", "/test", nil)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	assert.Contains(t, w.Body.String(), "success")
}

func TestMiddleware_RateLimitExceeded(t *testing.T) {
	_, router := setupTestMiddleware()

	for i := 0; i < 3; i++ {
		req := httptest.NewRequest("GET", "/test", nil)
		req.RemoteAddr = "192.168.1.1:1234"
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)
		assert.Equal(t, http.StatusOK, w.Code)
	}

	req := httptest.NewRequest("GET", "/test", nil)
	req.RemoteAddr = "192.168.1.1:1234"
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusTooManyRequests, w.Code)
	assert.Contains(t, w.Body.String(), "you have reached the maximum number of requests")
}

func TestMiddleware_Headers(t *testing.T) {
	_, router := setupTestMiddleware()

	req := httptest.NewRequest("GET", "/test", nil)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	assert.NotEmpty(t, w.Header().Get("X-RateLimit-Limit"))
	assert.NotEmpty(t, w.Header().Get("X-RateLimit-Remaining"))
	assert.NotEmpty(t, w.Header().Get("X-RateLimit-Reset"))
}

func TestMiddleware_TokenPriority(t *testing.T) {
	_, router := setupTestMiddleware()

	req := httptest.NewRequest("GET", "/test", nil)
	req.Header.Set("API_KEY", "test-token")
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	assert.Equal(t, "5", w.Header().Get("X-RateLimit-Limit"))
}

func TestMiddleware_ExtractIP_XForwardedFor(t *testing.T) {
	middleware, router := setupTestMiddleware()

	req := httptest.NewRequest("GET", "/test", nil)
	req.Header.Set("X-Forwarded-For", "10.0.0.1, 10.0.0.2")
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	c, _ := gin.CreateTestContext(w)
	c.Request = req
	ip := middleware.extractIP(c)
	assert.Equal(t, "10.0.0.1", ip)
}
