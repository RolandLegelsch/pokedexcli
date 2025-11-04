package pokecache

import (
	"fmt"
	"sync"
	"testing"
	"time"
)

func TestAddGet(t *testing.T) {
	const interval = 5 * time.Second
	cases := []struct {
		key string
		val []byte
	}{
		{
			key: "https://example.com",
			val: []byte("testdata"),
		},
		{
			key: "https://example.com/path",
			val: []byte("moretestdata"),
		},
	}

	for i, c := range cases {
		t.Run(fmt.Sprintf("Test case %v", i), func(t *testing.T) {
			cache := NewCache(interval)
			cache.Add(c.key, c.val)
			val, ok := cache.Get(c.key)
			if !ok {
				t.Errorf("expected to find key")
				return
			}
			if string(val) != string(c.val) {
				t.Errorf("expected to find value")
				return
			}
		})
	}
}

func TestReapLoop(t *testing.T) {
	const baseTime = 5 * time.Millisecond
	const waitTime = baseTime + 5*time.Millisecond
	cache := NewCache(baseTime)
	cache.Add("https://example.com", []byte("testdata"))

	_, ok := cache.Get("https://example.com")
	if !ok {
		t.Errorf("expected to find key")
		return
	}

	time.Sleep(waitTime)

	_, ok = cache.Get("https://example.com")
	if ok {
		t.Errorf("expected to not find key")
		return
	}
}

func TestGetNonExistent(t *testing.T) {
	const interval = 5 * time.Second
	cache := NewCache(interval)

	_, ok := cache.Get("https://nonexistent.com")
	if ok {
		t.Errorf("expected to not find key that was never added")
	}
}

func TestOverwriteKey(t *testing.T) {
	const interval = 5 * time.Second
	cache := NewCache(interval)

	key := "https://example.com"
	firstVal := []byte("first value")
	secondVal := []byte("second value")

	cache.Add(key, firstVal)
	cache.Add(key, secondVal)

	val, ok := cache.Get(key)
	if !ok {
		t.Errorf("expected to find key")
		return
	}
	if string(val) != string(secondVal) {
		t.Errorf("expected to find updated value, got %s, want %s", string(val), string(secondVal))
	}
}

func TestConcurrentAccess(t *testing.T) {
	const interval = 5 * time.Second
	cache := NewCache(interval)

	var wg sync.WaitGroup
	numGoroutines := 100

	// Concurrent writes
	for i := 0; i < numGoroutines; i++ {
		wg.Add(1)
		go func(n int) {
			defer wg.Done()
			key := fmt.Sprintf("key-%d", n)
			val := []byte(fmt.Sprintf("value-%d", n))
			cache.Add(key, val)
		}(i)
	}

	wg.Wait()

	// Concurrent reads
	for i := 0; i < numGoroutines; i++ {
		wg.Add(1)
		go func(n int) {
			defer wg.Done()
			key := fmt.Sprintf("key-%d", n)
			expectedVal := fmt.Sprintf("value-%d", n)
			val, ok := cache.Get(key)
			if !ok {
				t.Errorf("expected to find key %s", key)
				return
			}
			if string(val) != expectedVal {
				t.Errorf("got %s, want %s", string(val), expectedVal)
			}
		}(i)
	}

	wg.Wait()
}

func TestMultipleReaps(t *testing.T) {
	const baseTime = 10 * time.Millisecond
	cache := NewCache(baseTime)

	// Add first entry
	cache.Add("key1", []byte("value1"))
	time.Sleep(5 * time.Millisecond)

	// Add second entry (5ms after first)
	cache.Add("key2", []byte("value2"))

	// After baseTime + buffer, first should be gone, second should remain
	time.Sleep(baseTime)

	_, ok := cache.Get("key1")
	if ok {
		t.Errorf("expected key1 to be reaped")
	}

	_, ok = cache.Get("key2")
	if !ok {
		t.Errorf("expected key2 to still exist")
	}
}

func TestEmptyCache(t *testing.T) {
	const interval = 5 * time.Second
	cache := NewCache(interval)

	// Try to get from empty cache
	_, ok := cache.Get("any-key")
	if ok {
		t.Errorf("expected empty cache to return false")
	}
}

func TestReapLoopDoesNotBlock(t *testing.T) {
	const interval = 1 * time.Second

	// This test ensures NewCache returns immediately
	// and doesn't block on reapLoop
	done := make(chan bool, 1)

	go func() {
		_ = NewCache(interval)
		done <- true
	}()

	select {
	case <-done:
		// Success - NewCache returned
	case <-time.After(100 * time.Millisecond):
		t.Errorf("NewCache blocked for too long, reapLoop might not be in goroutine")
	}
}
