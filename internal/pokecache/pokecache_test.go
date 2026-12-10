package pokecache

import (
	"testing"
	"time"
)

func TestAddGet(t *testing.T) {
	const interval = 5 * time.Second
	cases := []struct {
		key string
		val []byte
	}{
		{"https://example.com", []byte("testdata")},
		{"https://example.com/path", []byte("moretestdata")},
		{"empty-value", []byte{}},
	}

	cache := NewCache(interval)
	for _, c := range cases {
		cache.Add(c.key, c.val)
	}

	for _, c := range cases {
		got, ok := cache.Get(c.key)
		if !ok {
			t.Errorf("expected to find key %q", c.key)
			continue
		}
		if string(got) != string(c.val) {
			t.Errorf("key %q: expected %q, got %q", c.key, c.val, got)
		}
	}
}

func TestGetMissing(t *testing.T) {
	cache := NewCache(5 * time.Second)

	got, ok := cache.Get("missing")
	if ok {
		t.Error("expected ok to be false for a missing key")
	}
	if got != nil {
		t.Errorf("expected nil for a missing key, got %q", got)
	}

	cache.Add("present", []byte("value"))
	if _, ok := cache.Get("missing"); ok {
		t.Error("expected ok to be false for a missing key with other keys stored")
	}
}

func TestAddReplacesValue(t *testing.T) {
	cache := NewCache(5 * time.Second)
	cache.Add("a", []byte("first"))
	cache.Add("b", []byte("untouched"))
	cache.Add("a", []byte("second"))

	got, ok := cache.Get("a")
	if !ok {
		t.Fatal("expected to find key a")
	}
	if string(got) != "second" {
		t.Errorf("expected %q, got %q", "second", got)
	}

	got, ok = cache.Get("b")
	if !ok {
		t.Fatal("expected to find key b")
	}
	if string(got) != "untouched" {
		t.Errorf("expected %q, got %q", "untouched", got)
	}
}

func TestFreshEntryStaysAvailable(t *testing.T) {
	cache := NewCache(time.Second)
	cache.Add("fresh", []byte("data"))

	time.Sleep(20 * time.Millisecond)

	got, ok := cache.Get("fresh")
	if !ok {
		t.Fatal("expected fresh entry to still be in the cache")
	}
	if string(got) != "data" {
		t.Errorf("expected %q, got %q", "data", got)
	}
}

func TestReapLoopRemovesOldEntries(t *testing.T) {
	const interval = 10 * time.Millisecond
	cache := NewCache(interval)
	cache.Add("old", []byte("data"))

	if _, ok := cache.Get("old"); !ok {
		t.Fatal("expected entry to exist right after Add")
	}

	// The entry has to expire and then a tick has to run, so poll
	// with a generous deadline instead of checking at one exact moment.
	deadline := time.Now().Add(time.Second)
	for time.Now().Before(deadline) {
		if _, ok := cache.Get("old"); !ok {
			return
		}
		time.Sleep(interval)
	}
	t.Error("expected old entry to be reaped")
}

func TestReapKeepsFreshRemovesOld(t *testing.T) {
	const interval = time.Minute
	// Long interval so the background loop never fires during this test;
	// reap is called directly with a controlled "now".
	cache := NewCache(time.Hour)

	now := time.Now()
	cache.mu.Lock()
	cache.entries["old"] = cacheEntry{createdAt: now.Add(-2 * interval), val: []byte("old")}
	cache.entries["fresh"] = cacheEntry{createdAt: now.Add(-interval / 2), val: []byte("fresh")}
	cache.mu.Unlock()

	cache.reap(now, interval)

	if _, ok := cache.Get("old"); ok {
		t.Error("expected old entry to be removed")
	}
	if _, ok := cache.Get("fresh"); !ok {
		t.Error("expected fresh entry to remain")
	}
}
