package storage

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestInMemoryStorage_Increment(t *testing.T) {
	storage := NewInMemoryStorage()
	defer storage.Close()

	val, err := storage.Increment("test-key", 1*time.Second)
	assert.NoError(t, err)
	assert.Equal(t, int64(1), val)

	val, err = storage.Increment("test-key", 1*time.Second)
	assert.NoError(t, err)
	assert.Equal(t, int64(2), val)
}

func TestInMemoryStorage_Get(t *testing.T) {
	storage := NewInMemoryStorage()
	defer storage.Close()

	val, err := storage.Get("non-existent")
	assert.NoError(t, err)
	assert.Equal(t, int64(0), val)

	_, _ = storage.Increment("test-key", 1*time.Second)
	val, err = storage.Get("test-key")
	assert.NoError(t, err)
	assert.Equal(t, int64(1), val)
}

func TestInMemoryStorage_SetBan(t *testing.T) {
	storage := NewInMemoryStorage()
	defer storage.Close()

	err := storage.SetBan("test-ip", 1*time.Second)
	assert.NoError(t, err)

	banned, err := storage.IsBanned("test-ip")
	assert.NoError(t, err)
	assert.True(t, banned)
}

func TestInMemoryStorage_IsBanned(t *testing.T) {
	storage := NewInMemoryStorage()
	defer storage.Close()

	banned, err := storage.IsBanned("test-ip")
	assert.NoError(t, err)
	assert.False(t, banned)

	_ = storage.SetBan("test-ip", 100*time.Millisecond)
	banned, err = storage.IsBanned("test-ip")
	assert.NoError(t, err)
	assert.True(t, banned)

	time.Sleep(150 * time.Millisecond)
	banned, err = storage.IsBanned("test-ip")
	assert.NoError(t, err)
	assert.False(t, banned)
}

func TestInMemoryStorage_Delete(t *testing.T) {
	storage := NewInMemoryStorage()
	defer storage.Close()

	_, _ = storage.Increment("test-key", 1*time.Second)
	err := storage.Delete("test-key")
	assert.NoError(t, err)

	val, err := storage.Get("test-key")
	assert.NoError(t, err)
	assert.Equal(t, int64(0), val)
}

func TestInMemoryStorage_GetTTL(t *testing.T) {
	storage := NewInMemoryStorage()
	defer storage.Close()

	ttl, err := storage.GetTTL("non-existent")
	assert.NoError(t, err)
	assert.Equal(t, -2*time.Second, ttl)

	_, _ = storage.Increment("test-key", 5*time.Second)
	ttl, err = storage.GetTTL("test-key")
	assert.NoError(t, err)
	assert.True(t, ttl > 0 && ttl <= 5*time.Second)
}

func TestInMemoryStorage_Expiration(t *testing.T) {
	storage := NewInMemoryStorage()
	defer storage.Close()

	_, _ = storage.Increment("test-key", 100*time.Millisecond)
	val, _ := storage.Get("test-key")
	assert.Equal(t, int64(1), val)

	time.Sleep(150 * time.Millisecond)
	val, _ = storage.Get("test-key")
	assert.Equal(t, int64(0), val)
}
