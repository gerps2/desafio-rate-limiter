package algorithms

import (
	"testing"
	"time"

	"github.com/gprudencio/rate-limiter/shared/ratelimiter/storage"
	"github.com/stretchr/testify/assert"
)

func TestSlidingWindowAlgorithm_Allow(t *testing.T) {
	store := storage.NewInMemoryStorage()
	defer store.Close()

	algo := NewSlidingWindowAlgorithm()
	limit := 5
	window := 1 * time.Second

	for i := 1; i <= limit; i++ {
		info, err := algo.Allow(store, "test-user", limit, window)
		assert.NoError(t, err)
		assert.True(t, info.Allowed)
		assert.Equal(t, limit, info.Limit)
	}

	info, err := algo.Allow(store, "test-user", limit, window)
	assert.NoError(t, err)
	assert.False(t, info.Allowed)
}

func TestSlidingWindowAlgorithm_DifferentUsers(t *testing.T) {
	store := storage.NewInMemoryStorage()
	defer store.Close()

	algo := NewSlidingWindowAlgorithm()
	limit := 3
	window := 1 * time.Second

	info1, err := algo.Allow(store, "user1", limit, window)
	assert.NoError(t, err)
	assert.True(t, info1.Allowed)

	info2, err := algo.Allow(store, "user2", limit, window)
	assert.NoError(t, err)
	assert.True(t, info2.Allowed)

	assert.Equal(t, limit-1, info1.Remaining)
	assert.Equal(t, limit-1, info2.Remaining)
}
