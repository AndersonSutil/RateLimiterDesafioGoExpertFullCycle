package storage

import "context"

type Storage interface {
	Increment(ctx context.Context, key string) (int, error)
	Get(ctx context.Context, key string) (int, error)
	SetExpiration(ctx context.Context, key string, seconds int) error
	IsBlocked(ctx context.Context, key string) (bool, error)
	Block(ctx context.Context, key string, seconds int) error
}
