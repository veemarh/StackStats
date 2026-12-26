package collector

import (
	"log/slog"
	"testing"
	"time"
)

func TestNewAppliesSafeDefaults(t *testing.T) {
	t.Parallel()
	c := New(nil, nil, slog.Default(), 0, 0, 1999, 10)
	if c.pageSize != 100 {
		t.Fatalf("pageSize=%d", c.pageSize)
	}
	if c.fromYear != 2019 {
		t.Fatalf("fromYear=%d", c.fromYear)
	}
	if c.delay != 1500*time.Millisecond {
		t.Fatalf("delay=%s", c.delay)
	}
	if c.pagesPerMonth != 0 {
		t.Fatalf("pagesPerMonth=%d (0 means unlimited)", c.pagesPerMonth)
	}
}
