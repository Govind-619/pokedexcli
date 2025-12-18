package pokecache

import (
	"testing"
	"time"
)

func TestCacheAddGetAndReap(t *testing.T) {
	cache := NewCache(50 * time.Millisecond)

	key := "test-key"
	value := []byte("test-value")

	cache.Add(key, value)

	// Should be present immediately
	got, ok := cache.Get(key)
	if !ok {
		t.Fatalf("expected key to exist in cache")
	}
	if string(got) != string(value) {
		t.Fatalf("expected %s, got %s", value, got)
	}

	// Wait for entry to expire
	time.Sleep(80 * time.Millisecond)

	_, ok = cache.Get(key)
	if ok {
		t.Fatalf("expected key to be reaped from cache")
	}
}
