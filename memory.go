package cache

import (
	"context"
	"sync"
	"time"
)

// MemoryStore is a process-local counterpart to PHP's array cache. Its zero
// value is ready to use. It expires entries on lookup and suits tests and
// standalone engines with a bounded set of keys.
type MemoryStore struct {
	mu      sync.Mutex
	entries map[string]memoryEntry
	now     func() time.Time
}

type memoryEntry struct {
	html    string
	expires time.Time
}

// NewMemoryStore creates an array-like cache with an optional clock. For
// deterministic testing, supply the same time source as Config.Now.
func NewMemoryStore(now func() time.Time) *MemoryStore {
	return &MemoryStore{now: now}
}

func (m *MemoryStore) clock() time.Time {
	if m.now != nil {
		return m.now()
	}
	return time.Now()
}

// Get reads a live chunk, as PHP's Cache::get does.
func (m *MemoryStore) Get(ctx context.Context, key string) (string, bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if err := ctx.Err(); err != nil {
		return "", false, err
	}
	entry, ok := m.entries[key]
	if !ok {
		return "", false, nil
	}
	if !m.clock().Before(entry.expires) {
		delete(m.entries, key)
		return "", false, nil
	}
	return entry.html, true, nil
}

// Put replaces a chunk and its expiry, as PHP's Cache::put does. Zero or
// negative TTL removes the entry.
func (m *MemoryStore) Put(ctx context.Context, key, html string, ttl time.Duration) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if err := ctx.Err(); err != nil {
		return err
	}
	if ttl <= 0 {
		delete(m.entries, key)
		return nil
	}
	if m.entries == nil {
		m.entries = make(map[string]memoryEntry)
	}
	m.entries[key] = memoryEntry{html: html, expires: m.clock().Add(ttl)}
	return nil
}
