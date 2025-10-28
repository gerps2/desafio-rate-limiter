package storage

import (
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func setupTestRedis(t *testing.T) (*RedisStorage, *miniredis.Miniredis) {
	mr := miniredis.RunT(t)

	storage, err := NewRedisStorage(mr.Host(), mr.Port(), "", 0)
	require.NoError(t, err)
	require.NotNil(t, storage)

	return storage, mr
}

func TestNewRedisStorage_Success(t *testing.T) {
	mr := miniredis.RunT(t)
	defer mr.Close()

	storage, err := NewRedisStorage(mr.Host(), mr.Port(), "", 0)

	assert.NoError(t, err)
	assert.NotNil(t, storage)
	assert.NotNil(t, storage.client)

	storage.Close()
}

func TestNewRedisStorage_ConnectionFailure(t *testing.T) {
	storage, err := NewRedisStorage("invalid-host", "9999", "", 0)

	assert.Error(t, err)
	assert.Nil(t, storage)
	assert.Contains(t, err.Error(), "failed to connect to redis")
}

func TestRedisStorage_Increment(t *testing.T) {
	storage, mr := setupTestRedis(t)
	defer storage.Close()
	defer mr.Close()

	val, err := storage.Increment("test:key", 5*time.Second)
	assert.NoError(t, err)
	assert.Equal(t, int64(1), val)

	val, err = storage.Increment("test:key", 5*time.Second)
	assert.NoError(t, err)
	assert.Equal(t, int64(2), val)
}

func TestRedisStorage_Increment_SetsExpiration(t *testing.T) {
	storage, mr := setupTestRedis(t)
	defer storage.Close()
	defer mr.Close()

	_, err := storage.Increment("test:key", 10*time.Second)
	assert.NoError(t, err)

	ttl, err := storage.GetTTL("test:key")
	assert.NoError(t, err)
	assert.True(t, ttl > 0 && ttl <= 10*time.Second)
}

func TestRedisStorage_Get(t *testing.T) {
	storage, mr := setupTestRedis(t)
	defer storage.Close()
	defer mr.Close()

	val, err := storage.Get("nonexistent")
	assert.NoError(t, err)
	assert.Equal(t, int64(0), val)

	_, err = storage.Increment("test:key", 5*time.Second)
	assert.NoError(t, err)

	val, err = storage.Get("test:key")
	assert.NoError(t, err)
	assert.Equal(t, int64(1), val)
}

func TestRedisStorage_SetBan(t *testing.T) {
	storage, mr := setupTestRedis(t)
	defer storage.Close()
	defer mr.Close()

	err := storage.SetBan("test:ip", 5*time.Second)
	assert.NoError(t, err)

	banned, err := storage.IsBanned("test:ip")
	assert.NoError(t, err)
	assert.True(t, banned)
}

func TestRedisStorage_IsBanned(t *testing.T) {
	storage, mr := setupTestRedis(t)
	defer storage.Close()
	defer mr.Close()

	banned, err := storage.IsBanned("test:ip")
	assert.NoError(t, err)
	assert.False(t, banned)

	err = storage.SetBan("test:ip", 5*time.Second)
	assert.NoError(t, err)

	banned, err = storage.IsBanned("test:ip")
	assert.NoError(t, err)
	assert.True(t, banned)
}

func TestRedisStorage_IsBanned_ExpiresAfterDuration(t *testing.T) {
	storage, mr := setupTestRedis(t)
	defer storage.Close()
	defer mr.Close()

	err := storage.SetBan("test:ip", 1*time.Second)
	assert.NoError(t, err)

	banned, err := storage.IsBanned("test:ip")
	assert.NoError(t, err)
	assert.True(t, banned)

	mr.FastForward(2 * time.Second)

	banned, err = storage.IsBanned("test:ip")
	assert.NoError(t, err)
	assert.False(t, banned)
}

func TestRedisStorage_Delete(t *testing.T) {
	storage, mr := setupTestRedis(t)
	defer storage.Close()
	defer mr.Close()

	_, err := storage.Increment("test:key", 5*time.Second)
	assert.NoError(t, err)

	err = storage.Delete("test:key")
	assert.NoError(t, err)

	val, err := storage.Get("test:key")
	assert.NoError(t, err)
	assert.Equal(t, int64(0), val)
}

func TestRedisStorage_GetTTL(t *testing.T) {
	storage, mr := setupTestRedis(t)
	defer storage.Close()
	defer mr.Close()

	_, err := storage.Increment("test:key", 10*time.Second)
	assert.NoError(t, err)

	ttl, err := storage.GetTTL("test:key")
	assert.NoError(t, err)
	assert.True(t, ttl > 0 && ttl <= 10*time.Second)
}

func TestRedisStorage_GetTTL_NonExistentKey(t *testing.T) {
	storage, mr := setupTestRedis(t)
	defer storage.Close()
	defer mr.Close()

	ttl, err := storage.GetTTL("nonexistent")
	assert.NoError(t, err)
	assert.Equal(t, time.Duration(-2), ttl)
}

func TestRedisStorage_Close(t *testing.T) {
	storage, mr := setupTestRedis(t)
	defer mr.Close()

	err := storage.Close()
	assert.NoError(t, err)
}

func TestRedisStorage_MultipleOperations(t *testing.T) {
	storage, mr := setupTestRedis(t)
	defer storage.Close()
	defer mr.Close()

	val, err := storage.Increment("counter", 5*time.Second)
	assert.NoError(t, err)
	assert.Equal(t, int64(1), val)

	val, err = storage.Increment("counter", 5*time.Second)
	assert.NoError(t, err)
	assert.Equal(t, int64(2), val)

	val, err = storage.Get("counter")
	assert.NoError(t, err)
	assert.Equal(t, int64(2), val)

	err = storage.SetBan("user:123", 10*time.Second)
	assert.NoError(t, err)

	banned, err := storage.IsBanned("user:123")
	assert.NoError(t, err)
	assert.True(t, banned)

	err = storage.Delete("counter")
	assert.NoError(t, err)

	val, err = storage.Get("counter")
	assert.NoError(t, err)
	assert.Equal(t, int64(0), val)
}
