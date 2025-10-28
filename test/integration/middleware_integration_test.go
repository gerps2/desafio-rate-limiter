package integration

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/gin-gonic/gin"
	"github.com/gprudencio/rate-limiter/shared/config"
	"github.com/gprudencio/rate-limiter/shared/logger"
	"github.com/gprudencio/rate-limiter/shared/middleware/ratelimiter"
	limiter "github.com/gprudencio/rate-limiter/shared/ratelimiter"
	"github.com/gprudencio/rate-limiter/shared/ratelimiter/algorithms"
	"github.com/gprudencio/rate-limiter/shared/ratelimiter/metrics"
	"github.com/gprudencio/rate-limiter/shared/ratelimiter/storage"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type testResponse struct {
	Message string `json:"message"`
}

func setupTestServer(t *testing.T, cfg *config.Config) *TestServer {
	t.Helper()

	ts := SetupTestServer(t, cfg)

	ts.AddRoute("GET", "/test", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"message": "success"})
	})

	return ts
}

func TestMiddlewareIntegration_IPRateLimiting(t *testing.T) {
	cfg := &config.Config{
		RateLimiter: config.RateLimiterConfig{
			IPLimit:        5,
			Algorithm:      "fixed_window",
			Storage:        "redis",
			BlockDuration:  300,
			HeadersEnabled: true,
		},
	}

	ts := setupTestServer(t, cfg)
	defer ts.Teardown()
	router := ts.Router

	clientIP := "192.168.1.100"

	for i := 0; i < 5; i++ {
		req := httptest.NewRequest(http.MethodGet, "/test", nil)
		req.Header.Set("X-Forwarded-For", clientIP)
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)
		assert.Equal(t, "5", w.Header().Get("X-RateLimit-Limit"))

		var response testResponse
		err := json.Unmarshal(w.Body.Bytes(), &response)
		require.NoError(t, err)
		assert.Equal(t, "success", response.Message)
	}

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	req.Header.Set("X-Forwarded-For", clientIP)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusTooManyRequests, w.Code)
	assert.NotEmpty(t, w.Header().Get("Retry-After"))

	var response testResponse
	err := json.Unmarshal(w.Body.Bytes(), &response)
	require.NoError(t, err)
	assert.Contains(t, response.Message, "maximum number of requests")
}

func TestMiddlewareIntegration_TokenRateLimiting(t *testing.T) {
	cfg := &config.Config{
		RateLimiter: config.RateLimiterConfig{
			IPLimit: 5,
			TokenLimits: map[string]int{
				"token-abc": 10,
			},
			Algorithm:      "fixed_window",
			Storage:        "redis",
			BlockDuration:  300,
			HeadersEnabled: true,
		},
	}

	ts := setupTestServer(t, cfg)
	defer ts.Teardown()
	router := ts.Router

	token := "token-abc"

	for i := 0; i < 10; i++ {
		req := httptest.NewRequest(http.MethodGet, "/test", nil)
		req.Header.Set("API_KEY", token)
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)
		assert.Equal(t, "10", w.Header().Get("X-RateLimit-Limit"))
	}

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	req.Header.Set("API_KEY", token)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusTooManyRequests, w.Code)
}

func TestMiddlewareIntegration_TokenOverridesIP(t *testing.T) {
	cfg := &config.Config{
		RateLimiter: config.RateLimiterConfig{
			IPLimit: 2,
			TokenLimits: map[string]int{
				"token-xyz": 5,
			},
			Algorithm:      "fixed_window",
			Storage:        "redis",
			BlockDuration:  300,
			HeadersEnabled: true,
		},
	}

	ts := setupTestServer(t, cfg)
	defer ts.Teardown()
	router := ts.Router

	clientIP := "192.168.1.200"
	token := "token-xyz"

	for i := 0; i < 2; i++ {
		req := httptest.NewRequest(http.MethodGet, "/test", nil)
		req.Header.Set("X-Forwarded-For", clientIP)
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)
		assert.Equal(t, http.StatusOK, w.Code)
	}

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	req.Header.Set("X-Forwarded-For", clientIP)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	assert.Equal(t, http.StatusTooManyRequests, w.Code)

	for i := 0; i < 5; i++ {
		req := httptest.NewRequest(http.MethodGet, "/test", nil)
		req.Header.Set("X-Forwarded-For", clientIP)
		req.Header.Set("API_KEY", token)
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)
		assert.Equal(t, http.StatusOK, w.Code)
		assert.Equal(t, "5", w.Header().Get("X-RateLimit-Limit"))
	}

	req = httptest.NewRequest(http.MethodGet, "/test", nil)
	req.Header.Set("X-Forwarded-For", clientIP)
	req.Header.Set("API_KEY", token)
	w = httptest.NewRecorder()
	router.ServeHTTP(w, req)
	assert.Equal(t, http.StatusTooManyRequests, w.Code)
}

func TestMiddlewareIntegration_MultipleIPs(t *testing.T) {
	cfg := &config.Config{
		RateLimiter: config.RateLimiterConfig{
			IPLimit:        3,
			Algorithm:      "fixed_window",
			Storage:        "redis",
			BlockDuration:  300,
			HeadersEnabled: true,
		},
	}

	ts := setupTestServer(t, cfg)
	defer ts.Teardown()
	router := ts.Router

	ips := []string{"192.168.1.1", "192.168.1.2", "192.168.1.3"}

	for _, ip := range ips {
		for i := 0; i < 3; i++ {
			req := httptest.NewRequest(http.MethodGet, "/test", nil)
			req.Header.Set("X-Forwarded-For", ip)
			w := httptest.NewRecorder()

			router.ServeHTTP(w, req)
			assert.Equal(t, http.StatusOK, w.Code, "IP %s should be allowed", ip)
		}

		req := httptest.NewRequest(http.MethodGet, "/test", nil)
		req.Header.Set("X-Forwarded-For", ip)
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)
		assert.Equal(t, http.StatusTooManyRequests, w.Code, "IP %s should be blocked", ip)
	}
}

func TestMiddlewareIntegration_SlidingWindowAlgorithm(t *testing.T) {
	cfg := &config.Config{
		RateLimiter: config.RateLimiterConfig{
			IPLimit:        5,
			Algorithm:      "sliding_window",
			Storage:        "redis",
			BlockDuration:  300,
			HeadersEnabled: true,
		},
	}

	ts := setupTestServer(t, cfg)
	defer ts.Teardown()
	router := ts.Router

	clientIP := "192.168.1.50"

	for i := 0; i < 5; i++ {
		req := httptest.NewRequest(http.MethodGet, "/test", nil)
		req.Header.Set("X-Forwarded-For", clientIP)
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)
		assert.Equal(t, http.StatusOK, w.Code)
	}

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	req.Header.Set("X-Forwarded-For", clientIP)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	assert.Equal(t, http.StatusTooManyRequests, w.Code)

	time.Sleep(2 * time.Second)

	req = httptest.NewRequest(http.MethodGet, "/test", nil)
	req.Header.Set("X-Forwarded-For", clientIP)
	w = httptest.NewRecorder()
	router.ServeHTTP(w, req)
	assert.Equal(t, http.StatusTooManyRequests, w.Code)
}

func TestMiddlewareIntegration_RateLimitHeaders(t *testing.T) {
	cfg := &config.Config{
		RateLimiter: config.RateLimiterConfig{
			IPLimit:        10,
			Algorithm:      "fixed_window",
			Storage:        "redis",
			BlockDuration:  300,
			HeadersEnabled: true,
		},
	}

	ts := setupTestServer(t, cfg)
	defer ts.Teardown()
	router := ts.Router

	clientIP := "192.168.1.75"

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	req.Header.Set("X-Forwarded-For", clientIP)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	assert.Equal(t, "10", w.Header().Get("X-RateLimit-Limit"))
	assert.NotEmpty(t, w.Header().Get("X-RateLimit-Remaining"))
	assert.NotEmpty(t, w.Header().Get("X-RateLimit-Reset"))

	remaining := w.Header().Get("X-RateLimit-Remaining")
	assert.Equal(t, "9", remaining)
}

func TestMiddlewareIntegration_MemoryStorage(t *testing.T) {
	cfg := &config.Config{
		RateLimiter: config.RateLimiterConfig{
			IPLimit:        3,
			Algorithm:      "fixed_window",
			Storage:        "memory",
			BlockDuration:  300,
			HeadersEnabled: true,
		},
	}

	gin.SetMode(gin.TestMode)
	log := logger.New()

	store := storage.NewInMemoryStorage()
	algo := algorithms.NewFixedWindowAlgorithm()
	rateLimiter := limiter.NewRateLimiter(store, algo, cfg, log)
	metricsCollector := metrics.NewMetricsCollector()
	middleware := ratelimiter.NewMiddleware(rateLimiter, metricsCollector, cfg, log)

	router := gin.New()
	router.Use(middleware.Handle())
	router.GET("/test", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"message": "success"})
	})

	clientIP := "192.168.1.99"

	for i := 0; i < 3; i++ {
		req := httptest.NewRequest(http.MethodGet, "/test", nil)
		req.Header.Set("X-Forwarded-For", clientIP)
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)
		assert.Equal(t, http.StatusOK, w.Code)
	}

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	req.Header.Set("X-Forwarded-For", clientIP)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)
	assert.Equal(t, http.StatusTooManyRequests, w.Code)
}

func TestMiddlewareIntegration_ErrorHandling(t *testing.T) {
	cfg := &config.Config{
		RateLimiter: config.RateLimiterConfig{
			IPLimit:        5,
			Algorithm:      "fixed_window",
			Storage:        "redis",
			BlockDuration:  300,
			HeadersEnabled: true,
		},
	}

	miniRedis := miniredis.RunT(t)
	parts := strings.Split(miniRedis.Addr(), ":")

	store, err := storage.NewRedisStorage(parts[0], parts[1], "", 0)
	require.NoError(t, err)

	miniRedis.Close()

	log := logger.New()
	algo := algorithms.NewFixedWindowAlgorithm()
	rateLimiter := limiter.NewRateLimiter(store, algo, cfg, log)
	metricsCollector := metrics.NewMetricsCollector()
	middleware := ratelimiter.NewMiddleware(rateLimiter, metricsCollector, cfg, log)

	router := gin.New()
	router.Use(middleware.Handle())
	router.GET("/test", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"message": "success"})
	})

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	req.Header.Set("X-Forwarded-For", "192.168.1.1")
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusInternalServerError, w.Code)

	var response testResponse
	err = json.Unmarshal(w.Body.Bytes(), &response)
	require.NoError(t, err)
	assert.Equal(t, "Internal server error", response.Message)
}

func TestMiddlewareIntegration_ConcurrentRequests(t *testing.T) {
	cfg := &config.Config{
		RateLimiter: config.RateLimiterConfig{
			IPLimit:        10,
			Algorithm:      "fixed_window",
			Storage:        "redis",
			BlockDuration:  300,
			HeadersEnabled: true,
		},
	}

	ts := setupTestServer(t, cfg)
	defer ts.Teardown()
	router := ts.Router

	clientIP := "192.168.100.1"
	concurrentRequests := 15

	results := make(chan int, concurrentRequests)

	for i := 0; i < concurrentRequests; i++ {
		go func() {
			req := httptest.NewRequest(http.MethodGet, "/test", nil)
			req.Header.Set("X-Forwarded-For", clientIP)
			w := httptest.NewRecorder()

			router.ServeHTTP(w, req)
			results <- w.Code
		}()
	}

	okCount := 0
	blockedCount := 0

	for i := 0; i < concurrentRequests; i++ {
		code := <-results
		if code == http.StatusOK {
			okCount++
		} else if code == http.StatusTooManyRequests {
			blockedCount++
		}
	}

	assert.Equal(t, 10, okCount, "Should allow exactly 10 requests")
	assert.Equal(t, 5, blockedCount, "Should block exactly 5 requests")
}
