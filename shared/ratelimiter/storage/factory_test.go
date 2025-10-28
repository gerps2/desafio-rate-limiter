package storage

import (
	"testing"

	"github.com/gprudencio/rate-limiter/shared/config"
	"github.com/stretchr/testify/assert"
)

func TestNewStorage_Memory(t *testing.T) {
	cfg := &config.Config{
		RateLimiter: config.RateLimiterConfig{
			Storage: "memory",
		},
	}

	storage, err := NewStorage(cfg)
	assert.NoError(t, err)
	assert.NotNil(t, storage)
	assert.IsType(t, &InMemoryStorage{}, storage)
}

func TestNewStorage_UnsupportedType(t *testing.T) {
	cfg := &config.Config{
		RateLimiter: config.RateLimiterConfig{
			Storage: "unsupported",
		},
	}

	storage, err := NewStorage(cfg)
	assert.Error(t, err)
	assert.Nil(t, storage)
	assert.Contains(t, err.Error(), "unsupported storage type")
}
