package algorithms

import (
	"testing"

	"github.com/gprudencio/rate-limiter/shared/config"
	"github.com/stretchr/testify/assert"
)

func TestNewAlgorithm_FixedWindow(t *testing.T) {
	cfg := &config.Config{
		RateLimiter: config.RateLimiterConfig{
			Algorithm: "fixed_window",
		},
	}

	algo, err := NewAlgorithm(cfg)
	assert.NoError(t, err)
	assert.NotNil(t, algo)
	assert.IsType(t, &FixedWindowAlgorithm{}, algo)
}

func TestNewAlgorithm_SlidingWindow(t *testing.T) {
	cfg := &config.Config{
		RateLimiter: config.RateLimiterConfig{
			Algorithm: "sliding_window",
		},
	}

	algo, err := NewAlgorithm(cfg)
	assert.NoError(t, err)
	assert.NotNil(t, algo)
	assert.IsType(t, &SlidingWindowAlgorithm{}, algo)
}

func TestNewAlgorithm_TokenBucket(t *testing.T) {
	cfg := &config.Config{
		RateLimiter: config.RateLimiterConfig{
			Algorithm: "token_bucket",
		},
	}

	algo, err := NewAlgorithm(cfg)
	assert.NoError(t, err)
	assert.NotNil(t, algo)
	assert.IsType(t, &TokenBucketAlgorithm{}, algo)
}

func TestNewAlgorithm_Unsupported(t *testing.T) {
	cfg := &config.Config{
		RateLimiter: config.RateLimiterConfig{
			Algorithm: "unsupported",
		},
	}

	algo, err := NewAlgorithm(cfg)
	assert.Error(t, err)
	assert.Nil(t, algo)
	assert.Contains(t, err.Error(), "unsupported algorithm type")
}
