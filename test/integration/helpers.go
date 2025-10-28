package integration

import (
	"context"
	"strings"
	"testing"

	"github.com/alicebob/miniredis/v2"
	"github.com/gin-gonic/gin"
	"github.com/gprudencio/rate-limiter/shared/config"
	"github.com/gprudencio/rate-limiter/shared/logger"
	"github.com/gprudencio/rate-limiter/shared/middleware/ratelimiter"
	limiter "github.com/gprudencio/rate-limiter/shared/ratelimiter"
	"github.com/gprudencio/rate-limiter/shared/ratelimiter/algorithms"
	"github.com/gprudencio/rate-limiter/shared/ratelimiter/metrics"
	"github.com/gprudencio/rate-limiter/shared/ratelimiter/storage"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/require"
)

type TestServer struct {
	Router     *gin.Engine
	MiniRedis  *miniredis.Miniredis
	Config     *config.Config
	Middleware *ratelimiter.Middleware
	Storage    storage.Storage
}

func SetupTestServer(t *testing.T, cfg *config.Config) *TestServer {
	t.Helper()

	gin.SetMode(gin.TestMode)

	miniRedis := miniredis.RunT(t)

	redisClient := redis.NewClient(&redis.Options{
		Addr: miniRedis.Addr(),
	})
	ctx := context.Background()
	require.NoError(t, redisClient.Ping(ctx).Err())

	log := logger.New()

	var store storage.Storage
	var err error
	if cfg.RateLimiter.Storage == "redis" {
		parts := strings.Split(miniRedis.Addr(), ":")
		store, err = storage.NewRedisStorage(parts[0], parts[1], "", 0)
		require.NoError(t, err)
	} else {
		store = storage.NewInMemoryStorage()
	}

	var algo algorithms.Algorithm
	switch cfg.RateLimiter.Algorithm {
	case "fixed_window":
		algo = algorithms.NewFixedWindowAlgorithm()
	case "sliding_window":
		algo = algorithms.NewSlidingWindowAlgorithm()
	case "token_bucket":
		algo = algorithms.NewTokenBucketAlgorithm()
	default:
		algo = algorithms.NewFixedWindowAlgorithm()
	}

	rateLimiter := limiter.NewRateLimiter(store, algo, cfg, log)
	metricsCollector := metrics.NewMetricsCollector()
	middleware := ratelimiter.NewMiddleware(rateLimiter, metricsCollector, cfg, log)

	router := gin.New()
	router.Use(middleware.Handle())

	return &TestServer{
		Router:     router,
		MiniRedis:  miniRedis,
		Config:     cfg,
		Middleware: middleware,
		Storage:    store,
	}
}

func (ts *TestServer) Teardown() {
	if ts.MiniRedis != nil {
		ts.MiniRedis.Close()
	}
	if ts.Storage != nil {
		if closer, ok := ts.Storage.(interface{ Close() error }); ok {
			closer.Close()
		}
	}
}

func (ts *TestServer) AddRoute(method, path string, handler gin.HandlerFunc) {
	ts.Router.Handle(method, path, handler)
}

func (ts *TestServer) FlushRedis() {
	if ts.MiniRedis != nil {
		ts.MiniRedis.FlushAll()
	}
}

func NewDefaultConfig() *config.Config {
	return &config.Config{
		RateLimiter: config.RateLimiterConfig{
			IPLimit:        10,
			Algorithm:      "fixed_window",
			Storage:        "redis",
			BlockDuration:  300,
			HeadersEnabled: true,
		},
	}
}

func NewConfigWithIPLimit(limit int) *config.Config {
	cfg := NewDefaultConfig()
	cfg.RateLimiter.IPLimit = limit
	return cfg
}

func NewConfigWithTokenLimits(tokenLimits map[string]int) *config.Config {
	cfg := NewDefaultConfig()
	cfg.RateLimiter.TokenLimits = tokenLimits
	return cfg
}

func NewConfigWithAlgorithm(algorithm string) *config.Config {
	cfg := NewDefaultConfig()
	cfg.RateLimiter.Algorithm = algorithm
	return cfg
}

func NewConfigWithStorage(storageType string) *config.Config {
	cfg := NewDefaultConfig()
	cfg.RateLimiter.Storage = storageType
	return cfg
}
