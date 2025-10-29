package hx

import (
	"encoding/hex"
	"fmt"
	"hash/fnv"
	"sync"
	"time"
)

// Cacher is a cache store interface
type Cacher interface {
	// Get retrieves a cached item by key
	// returns the cached item and true if found, otherwise nil and false
	Get(string) (*CacheItem, bool)
	// Set stores a cache item
	Set(*CacheItem)
}

// CacheItem represents a cached value with metadata
type CacheItem struct {
	CachedAt time.Time     // time when the item was cached
	Key      string        // unique cache key
	TTL      time.Duration // time-to-live duration, 0 means no expiration
	Value    string        // the cached value
}

// cache is a cache store implementation
type cache struct {
	m  map[string]*CacheItem
	mu sync.RWMutex
}

// newCache creates a new cache store instance
func newCache() *cache {
	return &cache{
		m: make(map[string]*CacheItem),
	}
}

// Get retrieves a cached item by key
// returns the cached item and true if found, otherwise nil and false
func (c *cache) Get(key string) (*CacheItem, bool) {
	if key == "" {
		return nil, false
	}
	c.mu.RLock()
	v, ok := c.m[key]
	c.mu.RUnlock()

	if !ok {
		return nil, false
	}
	if v.TTL > 0 && time.Since(v.CachedAt) > v.TTL { // eviction
		c.mu.Lock()
		delete(c.m, key)
		c.mu.Unlock()
		return nil, false
	}
	return v, ok
}

// Set stores a cache item
func (c *cache) Set(v *CacheItem) {
	if v.Key == "" {
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()

	v.CachedAt = time.Now()
	c.m[v.Key] = v
}

// makeCacheKey generates a unique cache key based on the prefix and provided values
func makeCacheKey(prefix string, values ...any) string {
	h := fnv.New128a()
	for _, v := range values {
		fmt.Fprintf(h, "%T=%#v;", v, v)
	}
	sum := h.Sum(nil)
	return prefix + hex.EncodeToString(sum)
}
