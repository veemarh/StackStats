package cache

import (
	"sync"
	"time"
)

type entry struct {
	body []byte
	exp  time.Time
}

// Store is a simple in-memory TTL cache for serialized API responses.
type Store struct {
	mu    sync.RWMutex
	ttl   time.Duration
	items map[string]entry
}

func New(ttl time.Duration) *Store {
	if ttl <= 0 {
		ttl = 2 * time.Minute
	}
	return &Store{
		ttl:   ttl,
		items: make(map[string]entry),
	}
}

func (s *Store) Get(key string) ([]byte, bool) {
	if s == nil {
		return nil, false
	}
	s.mu.RLock()
	item, ok := s.items[key]
	s.mu.RUnlock()
	if !ok {
		return nil, false
	}
	if time.Now().After(item.exp) {
		s.mu.Lock()
		delete(s.items, key)
		s.mu.Unlock()
		return nil, false
	}
	return item.body, true
}

func (s *Store) Set(key string, body []byte) {
	if s == nil || len(body) == 0 {
		return
	}
	copied := make([]byte, len(body))
	copy(copied, body)
	s.mu.Lock()
	s.items[key] = entry{body: copied, exp: time.Now().Add(s.ttl)}
	s.mu.Unlock()
}

func (s *Store) Clear() {
	if s == nil {
		return
	}
	s.mu.Lock()
	s.items = make(map[string]entry)
	s.mu.Unlock()
}
