package cache

import (
	"testing"
	"time"
)

func TestStoreGetSetClear(t *testing.T) {
	t.Parallel()
	s := New(time.Minute)
	s.Set("stats", []byte(`{"total_questions":4}`))

	body, ok := s.Get("stats")
	if !ok {
		t.Fatal("expected cache hit")
	}
	if string(body) != `{"total_questions":4}` {
		t.Fatalf("body=%s", body)
	}

	s.Clear()
	if _, ok := s.Get("stats"); ok {
		t.Fatal("expected miss after Clear")
	}
}

func TestStoreExpires(t *testing.T) {
	t.Parallel()
	s := New(30 * time.Millisecond)
	s.Set("k", []byte("v"))
	time.Sleep(50 * time.Millisecond)
	if _, ok := s.Get("k"); ok {
		t.Fatal("expected expired entry to miss")
	}
}

func TestNilStoreIsSafe(t *testing.T) {
	t.Parallel()
	var s *Store
	if _, ok := s.Get("x"); ok {
		t.Fatal("nil store must miss")
	}
	s.Set("x", []byte("y"))
	s.Clear()
}

func TestNewDefaultsTTL(t *testing.T) {
	t.Parallel()
	s := New(0)
	if s.ttl != 2*time.Minute {
		t.Fatalf("ttl=%s", s.ttl)
	}
}
