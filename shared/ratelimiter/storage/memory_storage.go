package storage

import (
	"fmt"
	"sync"
	"time"
)

type memoryItem struct {
	value     int64
	expiresAt time.Time
}

type InMemoryStorage struct {
	data   sync.Map
	mu     sync.RWMutex
	stopCh chan struct{}
}

func NewInMemoryStorage() *InMemoryStorage {
	storage := &InMemoryStorage{
		stopCh: make(chan struct{}),
	}
	go storage.cleanupExpired()
	return storage
}

func (m *InMemoryStorage) Increment(key string, window time.Duration) (int64, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	now := time.Now()
	expiresAt := now.Add(window)

	val, exists := m.data.Load(key)
	if !exists {
		item := &memoryItem{value: 1, expiresAt: expiresAt}
		m.data.Store(key, item)
		return 1, nil
	}

	item := val.(*memoryItem)
	if now.After(item.expiresAt) {
		item.value = 1
		item.expiresAt = expiresAt
	} else {
		item.value++
	}

	return item.value, nil
}

func (m *InMemoryStorage) Get(key string) (int64, error) {
	val, exists := m.data.Load(key)
	if !exists {
		return 0, nil
	}

	item := val.(*memoryItem)
	if time.Now().After(item.expiresAt) {
		m.data.Delete(key)
		return 0, nil
	}

	return item.value, nil
}

func (m *InMemoryStorage) SetBan(key string, duration time.Duration) error {
	banKey := fmt.Sprintf("ban:%s", key)
	item := &memoryItem{
		value:     1,
		expiresAt: time.Now().Add(duration),
	}
	m.data.Store(banKey, item)
	return nil
}

func (m *InMemoryStorage) IsBanned(key string) (bool, error) {
	banKey := fmt.Sprintf("ban:%s", key)
	val, exists := m.data.Load(banKey)
	if !exists {
		return false, nil
	}

	item := val.(*memoryItem)
	if time.Now().After(item.expiresAt) {
		m.data.Delete(banKey)
		return false, nil
	}

	return true, nil
}

func (m *InMemoryStorage) Delete(key string) error {
	m.data.Delete(key)
	return nil
}

func (m *InMemoryStorage) GetTTL(key string) (time.Duration, error) {
	val, exists := m.data.Load(key)
	if !exists {
		return -2 * time.Second, nil
	}

	item := val.(*memoryItem)
	now := time.Now()
	if now.After(item.expiresAt) {
		m.data.Delete(key)
		return -2 * time.Second, nil
	}

	return item.expiresAt.Sub(now), nil
}

func (m *InMemoryStorage) cleanupExpired() {
	ticker := time.NewTicker(1 * time.Minute)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			now := time.Now()
			m.data.Range(func(key, value interface{}) bool {
				item := value.(*memoryItem)
				if now.After(item.expiresAt) {
					m.data.Delete(key)
				}
				return true
			})
		case <-m.stopCh:
			return
		}
	}
}

func (m *InMemoryStorage) Close() error {
	close(m.stopCh)
	return nil
}
