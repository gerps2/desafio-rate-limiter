package algorithms

import (
	"testing"
	"time"

	"github.com/gprudencio/rate-limiter/shared/ratelimiter/storage"
	"github.com/stretchr/testify/assert"
)

func TestFixedWindowAlgorithm_Allow(t *testing.T) {
	store := storage.NewInMemoryStorage()
	defer store.Close()

	algo := NewFixedWindowAlgorithm()
	limit := 5
	window := 1 * time.Second

	for i := 1; i <= limit; i++ {
		info, err := algo.Allow(store, "test-user", limit, window)
		assert.NoError(t, err)
		assert.True(t, info.Allowed)
		assert.Equal(t, limit, info.Limit)
		assert.Equal(t, limit-i, info.Remaining)
	}

	info, err := algo.Allow(store, "test-user", limit, window)
	assert.NoError(t, err)
	assert.False(t, info.Allowed)
	assert.Equal(t, 0, info.Remaining)
}

func TestFixedWindowAlgorithm_Reset(t *testing.T) {
	store := storage.NewInMemoryStorage()
	defer store.Close()

	algo := NewFixedWindowAlgorithm()
	limit := 3
	window := 200 * time.Millisecond

	for i := 0; i < limit; i++ {
		info, _ := algo.Allow(store, "test-user", limit, window)
		assert.True(t, info.Allowed)
	}

	info, _ := algo.Allow(store, "test-user", limit, window)
	assert.False(t, info.Allowed)

	time.Sleep(250 * time.Millisecond)

	info, err := algo.Allow(store, "test-user", limit, window)
	assert.NoError(t, err)
	assert.True(t, info.Allowed)
	assert.Equal(t, limit-1, info.Remaining)
}
