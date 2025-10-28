package algorithms

import (
	"fmt"
	"time"

	"github.com/gprudencio/rate-limiter/shared/ratelimiter/storage"
)

type FixedWindowAlgorithm struct{}

func NewFixedWindowAlgorithm() *FixedWindowAlgorithm {
	return &FixedWindowAlgorithm{}
}

func (f *FixedWindowAlgorithm) Allow(store storage.Storage, identifier string, limit int, window time.Duration) (*RateLimitInfo, error) {
	key := fmt.Sprintf("fixed:%s", identifier)

	count, err := store.Increment(key, window)
	if err != nil {
		return nil, fmt.Errorf("failed to increment counter: %w", err)
	}

	ttl, err := store.GetTTL(key)
	if err != nil {
		ttl = window
	}

	remaining := limit - int(count)
	if remaining < 0 {
		remaining = 0
	}

	info := &RateLimitInfo{
		Allowed:   count <= int64(limit),
		Limit:     limit,
		Remaining: remaining,
		ResetAt:   time.Now().Add(ttl),
	}

	return info, nil
}
