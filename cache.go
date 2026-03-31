package main

import "sync"

// Cache interface (as required in assignment)
type Cache interface {
	Get(key string) (interface{}, bool)
	Set(key string, value interface{})
}

// InMemoryCache is our custom cache implementation
type InMemoryCache struct {
	data  map[string]interface{}
	mutex sync.Mutex
}

// NewCache creates and returns a new cache instance
func NewCache() *InMemoryCache {
	return &InMemoryCache{
		data: make(map[string]interface{}),
	}
}

// Get retrieves a value from cache
func (c *InMemoryCache) Get(key string) (interface{}, bool) {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	value, found := c.data[key]
	return value, found
}

// Set stores a value in cache
func (c *InMemoryCache) Set(key string, value interface{}) {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	c.data[key] = value
}