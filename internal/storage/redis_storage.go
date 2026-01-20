package storage

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"time"

	"github.com/redis/go-redis/v9"
)

type RedisStorage struct {
	client *redis.Client
}

func NewRedisStorage(host, port, password string) *RedisStorage {
	addr := fmt.Sprintf("%s:%s", host, port)
	client := redis.NewClient(&redis.Options{
		Addr:     addr,
		Password: password,
		DB:       0,
	})
	return &RedisStorage{client: client}
}

func (r *RedisStorage) Increment(ctx context.Context, key string) (int, error) {
	val, err := r.client.Incr(ctx, key).Result()
	if err != nil {
		return 0, err
	}
	if val == 1 {
		r.client.Expire(ctx, key, time.Second)
	}
	return int(val), nil
}

func (r *RedisStorage) Get(ctx context.Context, key string) (int, error) {
	val, err := r.client.Get(ctx, key).Result()
	if errors.Is(err, redis.Nil) {
		return 0, nil
	}
	if err != nil {
		return 0, err
	}
	return strconv.Atoi(val)
}

func (r *RedisStorage) SetExpiration(ctx context.Context, key string, seconds int) error {
	return r.client.Expire(ctx, key, time.Duration(seconds)*time.Second).Err()
}

func (r *RedisStorage) IsBlocked(ctx context.Context, key string) (bool, error) {
	blockKey := "block:" + key
	exists, err := r.client.Exists(ctx, blockKey).Result()
	if err != nil {
		return false, err
	}
	return exists > 0, nil
}

func (r *RedisStorage) Block(ctx context.Context, key string, seconds int) error {
	blockKey := "block:" + key
	return r.client.Set(ctx, blockKey, "1", time.Duration(seconds)*time.Second).Err()
}
