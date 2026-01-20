package storage

import (
	"context"
	"testing"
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

func TestStorageInterface(t *testing.T) {
	var _ Storage = (*MockStorage)(nil)
	// Este teste apenas garante que MockStorage implementa a interface Storage.
	// Se compilar, passou.
}
