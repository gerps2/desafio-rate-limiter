package config

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestLoad_WithDefaults(t *testing.T) {
	os.Clearenv()

	config := Load()

	assert.NotNil(t, config)
	assert.Equal(t, "8080", config.Server.Port)
	assert.Equal(t, "0.0.0.0", config.Server.Host)
	assert.Equal(t, "development", config.App.Env)
	assert.Equal(t, "redis", config.RateLimiter.Storage)
	assert.Equal(t, "sliding_window", config.RateLimiter.Algorithm)
	assert.Equal(t, 10, config.RateLimiter.IPLimit)
	assert.Equal(t, 100, config.RateLimiter.TokenDefaultLimit)
	assert.Equal(t, 300, config.RateLimiter.BlockDuration)
	assert.True(t, config.RateLimiter.MetricsEnabled)
	assert.True(t, config.RateLimiter.HeadersEnabled)
	assert.Equal(t, "localhost", config.RateLimiter.Redis.Host)
	assert.Equal(t, "6379", config.RateLimiter.Redis.Port)
}

func TestLoad_WithEnvironmentVariables(t *testing.T) {
	os.Clearenv()
	os.Setenv("PORT", "9090")
	os.Setenv("HOST", "127.0.0.1")
	os.Setenv("ENV", "production")
	os.Setenv("RATE_LIMITER_STORAGE", "memory")
	os.Setenv("RATE_LIMITER_ALGORITHM", "fixed_window")
	os.Setenv("RATE_LIMIT_IP", "20")
	os.Setenv("RATE_LIMIT_TOKEN_DEFAULT", "200")
	os.Setenv("RATE_LIMIT_BLOCK_DURATION", "600")
	os.Setenv("REDIS_HOST", "redis-server")
	os.Setenv("REDIS_PORT", "6380")

	config := Load()

	assert.Equal(t, "9090", config.Server.Port)
	assert.Equal(t, "127.0.0.1", config.Server.Host)
	assert.Equal(t, "production", config.App.Env)
	assert.Equal(t, "memory", config.RateLimiter.Storage)
	assert.Equal(t, "fixed_window", config.RateLimiter.Algorithm)
	assert.Equal(t, 20, config.RateLimiter.IPLimit)
	assert.Equal(t, 200, config.RateLimiter.TokenDefaultLimit)
	assert.Equal(t, 600, config.RateLimiter.BlockDuration)
	assert.Equal(t, "redis-server", config.RateLimiter.Redis.Host)
	assert.Equal(t, "6380", config.RateLimiter.Redis.Port)

	os.Clearenv()
}

func TestLoad_WithTokenLimits(t *testing.T) {
	os.Clearenv()

	config := Load()

	assert.NotNil(t, config.RateLimiter.TokenLimits)
	assert.IsType(t, map[string]int{}, config.RateLimiter.TokenLimits)

	os.Clearenv()
}
