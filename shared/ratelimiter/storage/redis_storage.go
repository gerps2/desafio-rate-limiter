package storage

import (
	"context"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

type RedisStorage struct {
	client *redis.Client
	ctx    context.Context
}

func NewRedisStorage(host, port, password string, db int) (*RedisStorage, error) {
	client := redis.NewClient(&redis.Options{
		Addr:         fmt.Sprintf("%s:%s", host, port),
		Password:     password,
		DB:           db,
		DialTimeout:  5 * time.Second,
		ReadTimeout:  3 * time.Second,
		WriteTimeout: 3 * time.Second,
		PoolSize:     10,
		MinIdleConns: 5,
	})

	ctx := context.Background()
	if err := client.Ping(ctx).Err(); err != nil {
		return nil, fmt.Errorf("failed to connect to redis: %w", err)
	}

	return &RedisStorage{
		client: client,
		ctx:    ctx,
	}, nil
}

func (r *RedisStorage) Increment(key string, window time.Duration) (int64, error) {
	pipe := r.client.Pipeline()
	incr := pipe.Incr(r.ctx, key)
	pipe.Expire(r.ctx, key, window)

	if _, err := pipe.Exec(r.ctx); err != nil {
		return 0, fmt.Errorf("failed to increment key: %w", err)
	}

	return incr.Val(), nil
}

func (r *RedisStorage) Get(key string) (int64, error) {
	val, err := r.client.Get(r.ctx, key).Int64()
	if err == redis.Nil {
		return 0, nil
	}
	if err != nil {
		return 0, fmt.Errorf("failed to get key: %w", err)
	}
	return val, nil
}

func (r *RedisStorage) SetBan(key string, duration time.Duration) error {
	banKey := fmt.Sprintf("ban:%s", key)
	if err := r.client.Set(r.ctx, banKey, "1", duration).Err(); err != nil {
		return fmt.Errorf("failed to set ban: %w", err)
	}
	return nil
}

func (r *RedisStorage) IsBanned(key string) (bool, error) {
	banKey := fmt.Sprintf("ban:%s", key)
	val, err := r.client.Exists(r.ctx, banKey).Result()
	if err != nil {
		return false, fmt.Errorf("failed to check ban: %w", err)
	}
	return val > 0, nil
}

func (r *RedisStorage) Delete(key string) error {
	if err := r.client.Del(r.ctx, key).Err(); err != nil {
		return fmt.Errorf("failed to delete key: %w", err)
	}
	return nil
}

func (r *RedisStorage) GetTTL(key string) (time.Duration, error) {
	ttl, err := r.client.TTL(r.ctx, key).Result()
	if err != nil {
		return 0, fmt.Errorf("failed to get TTL: %w", err)
	}
	return ttl, nil
}

func (r *RedisStorage) Close() error {
	return r.client.Close()
}
