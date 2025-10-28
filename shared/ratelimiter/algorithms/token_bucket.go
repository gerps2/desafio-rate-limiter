package algorithms

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/gprudencio/rate-limiter/shared/ratelimiter/storage"
)

type tokenBucketState struct {
	Tokens       float64   `json:"tokens"`
	LastRefillAt time.Time `json:"last_refill_at"`
}

type TokenBucketAlgorithm struct{}

func NewTokenBucketAlgorithm() *TokenBucketAlgorithm {
	return &TokenBucketAlgorithm{}
}

func (t *TokenBucketAlgorithm) Allow(store storage.Storage, identifier string, limit int, window time.Duration) (*RateLimitInfo, error) {
	stateKey := fmt.Sprintf("bucket:state:%s", identifier)

	now := time.Now()
	refillRate := float64(limit) / window.Seconds()

	var state tokenBucketState
	stateData, err := store.Get(stateKey)
	if err != nil || stateData == 0 {
		state = tokenBucketState{
			Tokens:       float64(limit),
			LastRefillAt: now,
		}
	} else {
		stateBytes := []byte(fmt.Sprintf("%d", stateData))
		if err := json.Unmarshal(stateBytes, &state); err != nil {
			state = tokenBucketState{
				Tokens:       float64(limit),
				LastRefillAt: now,
			}
		}
	}

	elapsed := now.Sub(state.LastRefillAt).Seconds()
	tokensToAdd := elapsed * refillRate
	state.Tokens = min(float64(limit), state.Tokens+tokensToAdd)
	state.LastRefillAt = now

	allowed := state.Tokens >= 1.0
	if allowed {
		state.Tokens -= 1.0
	}

	stateBytes, _ := json.Marshal(state)
	stateValue := string(stateBytes)
	_ = store.Delete(stateKey)
	_, _ = store.Increment(stateKey, window*2)

	remaining := int(state.Tokens)
	if remaining < 0 {
		remaining = 0
	}

	timeToRefill := time.Duration((1.0 - state.Tokens) / refillRate * float64(time.Second))
	resetAt := now.Add(timeToRefill)

	info := &RateLimitInfo{
		Allowed:   allowed,
		Limit:     limit,
		Remaining: remaining,
		ResetAt:   resetAt,
	}

	_ = stateValue

	return info, nil
}

func min(a, b float64) float64 {
	if a < b {
		return a
	}
	return b
}
