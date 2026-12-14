package cache

import (
	"container/list"
	"context"
	"sync"
	"time"
)

const (
	// DefaultMaxMemoryEntries is the default entry cap for MemoryStore.
	DefaultMaxMemoryEntries = 1024
	// DefaultMaxMemoryBytes is the default aggregate key+HTML byte cap for MemoryStore.
	DefaultMaxMemoryBytes = 16 << 20
)

// MemoryStore is a bounded, process-local counterpart to PHP's array cache.
// Its zero value is ready to use with DefaultMaxMemoryEntries and
// DefaultMaxMemoryBytes. Expired entries are reclaimed on lookup and write, and
// oldest entries are evicted when a capacity limit is reached.
type MemoryStore struct {
	// MaxEntries caps stored keys. Zero uses DefaultMaxMemoryEntries.
	MaxEntries int
	// MaxBytes caps total stored key and HTML bytes. Zero uses DefaultMaxMemoryBytes.
	MaxBytes int

	mu         sync.Mutex
	entries    map[string]*list.Element
	order      *list.List
	totalBytes int
	now        func() time.Time
}

type memoryEntry struct {
	key     string
	html    string
	expires time.Time
}

func (e memoryEntry) size() int { return len(e.key) + len(e.html) }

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

func (m *MemoryStore) limits() (maxEntries, maxBytes int) {
	maxEntries = m.MaxEntries
	if maxEntries <= 0 {
		maxEntries = DefaultMaxMemoryEntries
	}
	maxBytes = m.MaxBytes
	if maxBytes <= 0 {
		maxBytes = DefaultMaxMemoryBytes
	}
	return maxEntries, maxBytes
}

func (m *MemoryStore) removeElement(el *list.Element) {
	entry := el.Value.(memoryEntry)
	delete(m.entries, entry.key)
	m.order.Remove(el)
	m.totalBytes -= entry.size()
}

func (m *MemoryStore) deleteLocked(key string) {
	if el, ok := m.entries[key]; ok {
		m.removeElement(el)
	}
}

func (m *MemoryStore) evictExpiredFront(now time.Time) {
	if m.order == nil {
		return
	}
	for front := m.order.Front(); front != nil; {
		next := front.Next()
		if !now.Before(front.Value.(memoryEntry).expires) {
			m.removeElement(front)
			front = next
			continue
		}
		break
	}
}

func (m *MemoryStore) evictAllExpired(now time.Time) {
	if m.order == nil {
		return
	}
	for el := m.order.Front(); el != nil; {
		next := el.Next()
		if !now.Before(el.Value.(memoryEntry).expires) {
			m.removeElement(el)
		}
		el = next
	}
}

// Len returns the number of entries currently held in memory.
func (m *MemoryStore) Len() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return len(m.entries)
}

// Get reads a live chunk, as PHP's Cache::get does.
func (m *MemoryStore) Get(ctx context.Context, key string) (string, bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if err := ctx.Err(); err != nil {
		return "", false, err
	}
	el, ok := m.entries[key]
	if !ok {
		return "", false, nil
	}
	entry := el.Value.(memoryEntry)
	if !m.clock().Before(entry.expires) {
		m.removeElement(el)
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
	now := m.clock()
	m.evictExpiredFront(now)
	m.deleteLocked(key)
	if ttl <= 0 {
		return nil
	}
	maxEntries, maxBytes := m.limits()
	entry := memoryEntry{key: key, html: html, expires: now.Add(ttl)}
	size := entry.size()
	if size > maxBytes {
		return ErrBudget
	}
	if m.entries == nil {
		m.entries = make(map[string]*list.Element)
		m.order = list.New()
	}
	if len(m.entries) >= maxEntries || m.totalBytes+size > maxBytes {
		m.evictAllExpired(now)
	}
	for len(m.entries) >= maxEntries || m.totalBytes+size > maxBytes {
		front := m.order.Front()
		if front == nil {
			break
		}
		m.removeElement(front)
	}
	el := m.order.PushBack(entry)
	m.entries[key] = el
	m.totalBytes += size
	return nil
}
