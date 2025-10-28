package algorithms

import (
	"time"

	"github.com/gprudencio/rate-limiter/shared/ratelimiter/storage"
)

type RateLimitInfo struct {
	Allowed   bool
	Limit     int
	Remaining int
	ResetAt   time.Time
}

type Algorithm interface {
	Allow(storage storage.Storage, identifier string, limit int, window time.Duration) (*RateLimitInfo, error)
}
