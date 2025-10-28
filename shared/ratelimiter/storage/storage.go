package storage

import "time"

type Storage interface {
	Increment(key string, window time.Duration) (int64, error)
	Get(key string) (int64, error)
	SetBan(key string, duration time.Duration) error
	IsBanned(key string) (bool, error)
	Delete(key string) error
	GetTTL(key string) (time.Duration, error)
}
