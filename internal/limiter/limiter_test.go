package limiter

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
)

type MockStorage struct {
	counts  map[string]int
	blocked map[string]bool
}

func (m *MockStorage) Increment(ctx context.Context, key string) (int, error) {
	m.counts[key]++
	return m.counts[key], nil
}

func (m *MockStorage) Get(ctx context.Context, key string) (int, error) {
	return m.counts[key], nil
}

func (m *MockStorage) SetExpiration(ctx context.Context, key string, seconds int) error {
	return nil
}

func (m *MockStorage) IsBlocked(ctx context.Context, key string) (bool, error) {
	return m.blocked[key], nil
}

func (m *MockStorage) Block(ctx context.Context, key string, seconds int) error {
	m.blocked[key] = true
	return nil
}

func TestLimiter_Allow(t *testing.T) {
	storage := &MockStorage{
		counts:  make(map[string]int),
		blocked: make(map[string]bool),
	}
	l := NewLimiter(storage)
	ctx := context.Background()
	key := "test-key"
	limit := 2
	blockSeconds := 60

	// Primeira requisição
	allowed, _ := l.Allow(ctx, key, limit, blockSeconds)
	assert.True(t, allowed, "Deveria permitir a primeira requisição")

	// Segunda requisição
	allowed, _ = l.Allow(ctx, key, limit, blockSeconds)
	assert.True(t, allowed, "Deveria permitir a segunda requisição")

	// Terceira requisição (excede o limite)
	allowed, _ = l.Allow(ctx, key, limit, blockSeconds)
	assert.False(t, allowed, "Deveria bloquear a terceira requisição")

	// Quarta requisição (já bloqueado)
	allowed, _ = l.Allow(ctx, key, limit, blockSeconds)
	assert.False(t, allowed, "Deveria continuar bloqueado")
}
