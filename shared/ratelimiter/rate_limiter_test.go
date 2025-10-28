package ratelimiter

import (
	"testing"
	"time"

	"github.com/gprudencio/rate-limiter/shared/config"
	"github.com/gprudencio/rate-limiter/shared/logger"
	"github.com/gprudencio/rate-limiter/shared/ratelimiter/algorithms"
	"github.com/gprudencio/rate-limiter/shared/ratelimiter/storage"
	"github.com/stretchr/testify/assert"
)

func TestNewRateLimiter(t *testing.T) {
	store := storage.NewInMemoryStorage()
	defer store.Close()

	algo := algorithms.NewFixedWindowAlgorithm()
	cfg := &config.Config{
		RateLimiter: config.RateLimiterConfig{
			IPLimit:           10,
			TokenDefaultLimit: 100,
			BlockDuration:     300,
		},
	}
	log := logger.New()

	limiter := NewRateLimiter(store, algo, cfg, log)
	assert.NotNil(t, limiter)
}

func TestRateLimiter_CheckLimit_IP(t *testing.T) {
	store := storage.NewInMemoryStorage()
	defer store.Close()

	algo := algorithms.NewFixedWindowAlgorithm()
	cfg := &config.Config{
		RateLimiter: config.RateLimiterConfig{
			IPLimit:           3,
			TokenDefaultLimit: 100,
			BlockDuration:     1,
		},
	}
	log := logger.New()

	limiter := NewRateLimiter(store, algo, cfg, log)

	for i := 0; i < 3; i++ {
		result, err := limiter.CheckLimit("192.168.1.1", IdentifierTypeIP)
		assert.NoError(t, err)
		assert.True(t, result.Allowed)
		assert.Equal(t, 3, result.Limit)
	}

	result, err := limiter.CheckLimit("192.168.1.1", IdentifierTypeIP)
	assert.NoError(t, err)
	assert.False(t, result.Allowed)
	assert.Equal(t, 0, result.Remaining)
}

func TestRateLimiter_CheckLimit_Token(t *testing.T) {
	store := storage.NewInMemoryStorage()
	defer store.Close()

	algo := algorithms.NewFixedWindowAlgorithm()
	cfg := &config.Config{
		RateLimiter: config.RateLimiterConfig{
			IPLimit:           10,
			TokenDefaultLimit: 5,
			BlockDuration:     1,
		},
	}
	log := logger.New()

	limiter := NewRateLimiter(store, algo, cfg, log)

	for i := 0; i < 5; i++ {
		result, err := limiter.CheckLimit("token123", IdentifierTypeToken)
		assert.NoError(t, err)
		assert.True(t, result.Allowed)
		assert.Equal(t, 5, result.Limit)
	}

	result, err := limiter.CheckLimit("token123", IdentifierTypeToken)
	assert.NoError(t, err)
	assert.False(t, result.Allowed)
}

func TestRateLimiter_CheckLimit_TokenSpecific(t *testing.T) {
	store := storage.NewInMemoryStorage()
	defer store.Close()

	algo := algorithms.NewFixedWindowAlgorithm()
	cfg := &config.Config{
		RateLimiter: config.RateLimiterConfig{
			IPLimit:           10,
			TokenDefaultLimit: 5,
			TokenLimits: map[string]int{
				"premium": 100,
			},
			BlockDuration: 1,
		},
	}
	log := logger.New()

	limiter := NewRateLimiter(store, algo, cfg, log)

	result, err := limiter.CheckLimit("premium", IdentifierTypeToken)
	assert.NoError(t, err)
	assert.True(t, result.Allowed)
	assert.Equal(t, 100, result.Limit)
}

func TestRateLimiter_CheckLimit_Banned(t *testing.T) {
	store := storage.NewInMemoryStorage()
	defer store.Close()

	algo := algorithms.NewFixedWindowAlgorithm()
	cfg := &config.Config{
		RateLimiter: config.RateLimiterConfig{
			IPLimit:       2,
			BlockDuration: 2,
		},
	}
	log := logger.New()

	limiter := NewRateLimiter(store, algo, cfg, log)

	_, _ = limiter.CheckLimit("192.168.1.1", IdentifierTypeIP)
	_, _ = limiter.CheckLimit("192.168.1.1", IdentifierTypeIP)
	result, _ := limiter.CheckLimit("192.168.1.1", IdentifierTypeIP)
	assert.False(t, result.Allowed)
	assert.Equal(t, 2, result.RetryAfter)

	time.Sleep(100 * time.Millisecond)

	result2, err := limiter.CheckLimit("192.168.1.1", IdentifierTypeIP)
	assert.NoError(t, err)
	assert.False(t, result2.Allowed)
}
