package ratelimit

import (
	"context"
	"sync"
	"time"
)

// Store mendefinisikan operasi atomik untuk rate limiting dan pencatatan kegagalan login.
type Store interface {
	Allow(ctx context.Context, key string, limit int64, window time.Duration) (allowed bool, retryAfter time.Duration, err error)
	RecordFailure(ctx context.Context, key string, window time.Duration) (count int64, ttl time.Duration, err error)
	GetFailures(ctx context.Context, key string) (count int64, ttl time.Duration, err error)
	Reset(ctx context.Context, key string) error
	Ping(ctx context.Context) error
	Close() error
}

type memEntry struct {
	count     int64
	expiresAt time.Time
}

// MemoryStore adalah implementasi Store di memori untuk pengujian unit deterministik tanpa koneksi jaringan.
type MemoryStore struct {
	mu      sync.Mutex
	entries map[string]memEntry
	nowFunc func() time.Time
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		entries: make(map[string]memEntry),
		nowFunc: time.Now,
	}
}

func (m *MemoryStore) Allow(_ context.Context, key string, limit int64, window time.Duration) (bool, time.Duration, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	now := m.nowFunc()
	e, ok := m.entries[key]
	if !ok || !now.Before(e.expiresAt) {
		e = memEntry{count: 0, expiresAt: now.Add(window)}
	}
	e.count++
	m.entries[key] = e

	ttl := e.expiresAt.Sub(now)
	if ttl < 0 {
		ttl = 0
	}
	return e.count <= limit, ttl, nil
}

func (m *MemoryStore) RecordFailure(_ context.Context, key string, window time.Duration) (int64, time.Duration, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	now := m.nowFunc()
	e, ok := m.entries[key]
	if !ok || !now.Before(e.expiresAt) {
		e = memEntry{count: 0, expiresAt: now.Add(window)}
	}
	e.count++
	m.entries[key] = e

	return e.count, e.expiresAt.Sub(now), nil
}

func (m *MemoryStore) GetFailures(_ context.Context, key string) (int64, time.Duration, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	now := m.nowFunc()
	e, ok := m.entries[key]
	if !ok || !now.Before(e.expiresAt) {
		delete(m.entries, key)
		return 0, 0, nil
	}
	return e.count, e.expiresAt.Sub(now), nil
}

func (m *MemoryStore) Reset(_ context.Context, key string) error {
	m.mu.Lock()
	delete(m.entries, key)
	m.mu.Unlock()
	return nil
}

func (m *MemoryStore) Ping(_ context.Context) error { return nil }
func (m *MemoryStore) Close() error                 { return nil }
