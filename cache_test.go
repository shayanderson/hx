package hx

import (
	"testing"
	"time"
)

func TestCache(t *testing.T) {
	c := newCache()
	if c == nil {
		t.Fatal("expected cache instance, got nil")
	}
	if c.m == nil {
		t.Fatal("expected cache map to be initialized, got nil")
	}
	if len(c.m) != 0 {
		t.Fatalf("expected empty cache map, got length %d", len(c.m))
	}

	item := &CacheItem{
		Key:   "testKey",
		Value: "testValue",
	}
	c.Set(item)
	if len(c.m) != 1 {
		t.Fatalf("expected cache map length 1 after set, got %d", len(c.m))
	}
	v, ok := c.Get("testKey")
	if !ok {
		t.Fatal("expected to find cached item, got not found")
	}
	if v.Key != "testKey" {
		t.Fatalf("expected cached key 'testKey', got '%s'", v.Key)
	}
	if v.Value != "testValue" {
		t.Fatalf("expected cached value 'testValue', got '%s'", v.Value)
	}
	if v.TTL != 0 {
		t.Fatalf("expected TTL 0, got %v", v.TTL)
	}
	if v.CachedAt.IsZero() {
		t.Fatal("expected CachedAt to be set, got zero value")
	}

	v, ok = c.Get("testKey")
	if !ok {
		t.Fatal("expected to find cached item on second get, got not found")
	}
	if v.Key != "testKey" {
		t.Fatalf("expected cached key 'testKey' on second get, got '%s'", v.Key)
	}
	if v.Value != "testValue" {
		t.Fatalf("expected cached value 'testValue' on second get, got '%s'", v.Value)
	}
	if v.TTL != 0 {
		t.Fatalf("expected TTL 0 on second get, got %v", v.TTL)
	}
	if v.CachedAt.IsZero() {
		t.Fatal("expected CachedAt to be set on second get, got zero value")
	}

	v, ok = c.Get("nonExistentKey")
	if ok {
		t.Fatal("expected not to find non-existent key, got found")
	}
	if v != nil {
		t.Fatalf("expected nil value for non-existent key, got %+v", v)
	}
}

func TestCacheEmptyKey(t *testing.T) {
	c := newCache()
	if c == nil {
		t.Fatal("expected cache instance, got nil")
	}

	c.Set(&CacheItem{Value: "test"})
	if len(c.m) != 0 {
		t.Fatalf("expected cache map length 0 after setting item with empty key, got %d", len(c.m))
	}

	v, ok := c.Get("")
	if ok {
		t.Fatal("expected not to find item with empty key, got found")
	}
	if v != nil {
		t.Fatalf("expected nil value for empty key, got %+v", v)
	}
}

func TestCacheTTL(t *testing.T) {
	c := newCache()
	if c == nil {
		t.Fatal("expected cache instance, got nil")
	}

	item := &CacheItem{
		Key:   "tempKey",
		Value: "tempValue",
		TTL:   4 * time.Millisecond,
	}
	c.Set(item)
	v, ok := c.Get("tempKey")
	if !ok {
		t.Fatal("expected to find cached item before TTL expiry, got not found")
	}
	if v == nil {
		t.Fatal("expected non-nil cached item before TTL expiry, got nil")
	}

	time.Sleep(5 * time.Millisecond)
	v, ok = c.Get("tempKey")
	if ok {
		t.Fatal("expected not to find cached item after TTL expiry, got found")
	}
	if v != nil {
		t.Fatalf("expected nil cached item after TTL expiry, got %+v", v)
	}
}

func TestMakeCacheKey(t *testing.T) {
	k1 := makeCacheKey("prefix-", "value1", 123, true)
	want := "prefix-4b43931db3879cc7d0e83aa95010eaf5"
	if k1 != want {
		t.Fatalf("expected cache key '%s', got '%s'", want, k1)
	}
	k2 := makeCacheKey("", struct{ A string }{A: "test"})
	want = "56cfb97831f8071267e3c9adec6fe330"
	if k2 != want {
		t.Fatalf("expected cache key '%s', got '%s'", want, k2)
	}
}
