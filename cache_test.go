package main

import (
	"sync"
	"testing"
)

// Test basic Set and Get
func TestCacheSetAndGet(t *testing.T) {
	cache := NewCache()

	cache.Set("India", "data")

	value, found := cache.Get("India")

	if !found {
		t.Error("Expected key to be found")
	}

	if value != "data" {
		t.Error("Expected value to match")
	}
}

// Test concurrent access (race condition check)
func TestCacheConcurrency(t *testing.T) {
	cache := NewCache()
	wg := sync.WaitGroup{}

	for i := 0; i < 100; i++ {
		wg.Add(1)

		go func(i int) {
			defer wg.Done()
			cache.Set("key", i)
			cache.Get("key")
		}(i)
	}

	wg.Wait()
}