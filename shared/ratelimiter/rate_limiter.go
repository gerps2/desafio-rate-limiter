package ratelimiter

import (
	"fmt"
	"time"

	"github.com/gprudencio/rate-limiter/shared/config"
	"github.com/gprudencio/rate-limiter/shared/logger"
	"github.com/gprudencio/rate-limiter/shared/ratelimiter/algorithms"
	"github.com/gprudencio/rate-limiter/shared/ratelimiter/storage"
)

type IdentifierType string

const (
	IdentifierTypeIP    IdentifierType = "ip"
	IdentifierTypeToken IdentifierType = "token"
)

type CheckLimitResult struct {
	Allowed    bool
	Limit      int
	Remaining  int
	ResetAt    time.Time
	RetryAfter int
}

type RateLimiter struct {
	storage   storage.Storage
	algorithm algorithms.Algorithm
	config    *config.Config
	logger    logger.Logger
}

func NewRateLimiter(store storage.Storage, algo algorithms.Algorithm, cfg *config.Config, log logger.Logger) *RateLimiter {
	return &RateLimiter{
		storage:   store,
		algorithm: algo,
		config:    cfg,
		logger:    log,
	}
}

func (r *RateLimiter) CheckLimit(identifier string, identifierType IdentifierType) (*CheckLimitResult, error) {
	banned, err := r.storage.IsBanned(identifier)
	if err != nil {
		return nil, fmt.Errorf("failed to check ban status: %w", err)
	}

	if banned {
		ttl, _ := r.storage.GetTTL(fmt.Sprintf("ban:%s", identifier))
		retryAfter := int(ttl.Seconds())
		if retryAfter < 0 {
			retryAfter = r.config.RateLimiter.BlockDuration
		}

		return &CheckLimitResult{
			Allowed:    false,
			Limit:      0,
			Remaining:  0,
			ResetAt:    time.Now().Add(ttl),
			RetryAfter: retryAfter,
		}, nil
	}

	limit := r.getLimit(identifier, identifierType)
	window := 1 * time.Second

	info, err := r.algorithm.Allow(r.storage, identifier, limit, window)
	if err != nil {
		return nil, fmt.Errorf("failed to check rate limit: %w", err)
	}

	if !info.Allowed {
		blockDuration := time.Duration(r.config.RateLimiter.BlockDuration) * time.Second
		if err := r.storage.SetBan(identifier, blockDuration); err != nil {
			r.logger.Error("Failed to set ban for %s: %v", identifier, err)
		}

		return &CheckLimitResult{
			Allowed:    false,
			Limit:      info.Limit,
			Remaining:  0,
			ResetAt:    time.Now().Add(blockDuration),
			RetryAfter: r.config.RateLimiter.BlockDuration,
		}, nil
	}

	return &CheckLimitResult{
		Allowed:    info.Allowed,
		Limit:      info.Limit,
		Remaining:  info.Remaining,
		ResetAt:    info.ResetAt,
		RetryAfter: 0,
	}, nil
}

func (r *RateLimiter) getLimit(identifier string, identifierType IdentifierType) int {
	if identifierType == IdentifierTypeToken {
		if limit, exists := r.config.RateLimiter.TokenLimits[identifier]; exists {
			return limit
		}
		return r.config.RateLimiter.TokenDefaultLimit
	}
	return r.config.RateLimiter.IPLimit
}
