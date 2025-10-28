package algorithms

import (
	"fmt"
	"time"

	"github.com/gprudencio/rate-limiter/shared/ratelimiter/storage"
)

type SlidingWindowAlgorithm struct{}

func NewSlidingWindowAlgorithm() *SlidingWindowAlgorithm {
	return &SlidingWindowAlgorithm{}
}

func (s *SlidingWindowAlgorithm) Allow(store storage.Storage, identifier string, limit int, window time.Duration) (*RateLimitInfo, error) {
	now := time.Now()
	currentWindow := now.Unix() / int64(window.Seconds())
	previousWindow := currentWindow - 1

	currentKey := fmt.Sprintf("sliding:%s:%d", identifier, currentWindow)
	previousKey := fmt.Sprintf("sliding:%s:%d", identifier, previousWindow)

	currentCount, err := store.Get(currentKey)
	if err != nil {
		return nil, fmt.Errorf("failed to get current window count: %w", err)
	}

	previousCount, err := store.Get(previousKey)
	if err != nil {
		previousCount = 0
	}

	windowStart := time.Unix(currentWindow*int64(window.Seconds()), 0)
	elapsedInWindow := now.Sub(windowStart)
	weightedPrevious := float64(previousCount) * (1.0 - float64(elapsedInWindow)/float64(window))
	estimatedCount := int64(weightedPrevious) + currentCount

	allowed := estimatedCount < int64(limit)

	if allowed {
		newCount, err := store.Increment(currentKey, window*2)
		if err != nil {
			return nil, fmt.Errorf("failed to increment counter: %w", err)
		}
		currentCount = newCount
		estimatedCount = int64(weightedPrevious) + currentCount
	}

	remaining := limit - int(estimatedCount)
	if remaining < 0 {
		remaining = 0
	}

	windowEnd := windowStart.Add(window)
	resetAt := windowEnd

	info := &RateLimitInfo{
		Allowed:   allowed,
		Limit:     limit,
		Remaining: remaining,
		ResetAt:   resetAt,
	}

	return info, nil
}
