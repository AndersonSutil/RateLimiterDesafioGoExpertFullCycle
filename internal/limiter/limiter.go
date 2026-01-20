package limiter

import (
	"RateLimite_GoExpert/internal/storage"
	"context"
)

type Limiter struct {
	storage storage.Storage
}

func NewLimiter(storage storage.Storage) *Limiter {
	return &Limiter{storage: storage}
}

func (l *Limiter) Allow(ctx context.Context, key string, limit int, blockSeconds int) (bool, error) {
	blocked, err := l.storage.IsBlocked(ctx, key)
	if err != nil {
		return false, err
	}
	if blocked {
		return false, nil
	}

	count, err := l.storage.Increment(ctx, key)
	if err != nil {
		return false, err
	}

	if count > limit {
		err = l.storage.Block(ctx, key, blockSeconds)
		if err != nil {
			return false, err
		}
		return false, nil
	}

	return true, nil
}
