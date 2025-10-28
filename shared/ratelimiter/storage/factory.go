package storage

import (
	"fmt"

	"github.com/gprudencio/rate-limiter/shared/config"
)

func NewStorage(cfg *config.Config) (Storage, error) {
	switch cfg.RateLimiter.Storage {
	case "redis":
		return NewRedisStorage(
			cfg.RateLimiter.Redis.Host,
			cfg.RateLimiter.Redis.Port,
			cfg.RateLimiter.Redis.Password,
			cfg.RateLimiter.Redis.DB,
		)
	case "memory":
		return NewInMemoryStorage(), nil
	default:
		return nil, fmt.Errorf("unsupported storage type: %s", cfg.RateLimiter.Storage)
	}
}
