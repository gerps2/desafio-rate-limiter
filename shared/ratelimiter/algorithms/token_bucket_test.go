package algorithms

import (
	"testing"
	"time"

	"github.com/gprudencio/rate-limiter/shared/ratelimiter/storage"
	"github.com/stretchr/testify/assert"
)

func TestTokenBucketAlgorithm_Allow(t *testing.T) {
	store := storage.NewInMemoryStorage()
	defer store.Close()

	algo := NewTokenBucketAlgorithm()
	limit := 5
	window := 1 * time.Second

	info, err := algo.Allow(store, "test-user", limit, window)
	assert.NoError(t, err)
	assert.NotNil(t, info)
	assert.Equal(t, limit, info.Limit)
}

func TestTokenBucketAlgorithm_MultipleUsers(t *testing.T) {
	store := storage.NewInMemoryStorage()
	defer store.Close()

	algo := NewTokenBucketAlgorithm()
	limit := 3
	window := 1 * time.Second

	info1, err := algo.Allow(store, "user1", limit, window)
	assert.NoError(t, err)
	assert.NotNil(t, info1)

	info2, err := algo.Allow(store, "user2", limit, window)
	assert.NoError(t, err)
	assert.NotNil(t, info2)
}
