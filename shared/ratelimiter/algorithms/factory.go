package algorithms

import (
	"fmt"

	"github.com/gprudencio/rate-limiter/shared/config"
)

func NewAlgorithm(cfg *config.Config) (Algorithm, error) {
	switch cfg.RateLimiter.Algorithm {
	case "fixed_window":
		return NewFixedWindowAlgorithm(), nil
	case "sliding_window":
		return NewSlidingWindowAlgorithm(), nil
	case "token_bucket":
		return NewTokenBucketAlgorithm(), nil
	default:
		return nil, fmt.Errorf("unsupported algorithm type: %s", cfg.RateLimiter.Algorithm)
	}
}
