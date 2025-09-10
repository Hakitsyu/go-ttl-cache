package main

import (
	"context"
	"testing"
	"time"
)

func TestCacheSetGetNoExpiration(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	cache := NewCache[string](ctx, CacheOptions{clearInterval: 10 * time.Millisecond})

	cache.Set("key1", "value1", CacheEntryOptions{expiresAfter: 0})

	val, ok := cache.Get("key1")
	if !ok || *val != "value1" {
		t.Errorf("Expected value1, got %v", val)
	}
}

func TestCacheSetGetWithExpiration(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	cache := NewCache[string](ctx, CacheOptions{clearInterval: 10 * time.Millisecond})

	cache.Set("key2", "value2", CacheEntryOptions{expiresAfter: 20 * time.Millisecond})

	val, ok := cache.Get("key2")
	if !ok || *val != "value2" {
		t.Errorf("Expected value2, got %v", val)
	}

	time.Sleep(30 * time.Millisecond)
	val, ok = cache.Get("key2")
	if ok {
		t.Errorf("Expected key2 to be expired, but got %v", *val)
	}
}

func TestCacheDelete(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	cache := NewCache[string](ctx, CacheOptions{clearInterval: 10 * time.Millisecond})

	cache.Set("key3", "value3", CacheEntryOptions{})
	cache.Delete("key3")

	val, ok := cache.Get("key3")
	if ok {
		t.Errorf("Expected key3 to be deleted, but got %v", *val)
	}
}

func TestCacheClearExpired(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	cache := NewCache[string](ctx, CacheOptions{clearInterval: 10 * time.Millisecond})

	cache.Set("key4", "value4", CacheEntryOptions{expiresAfter: 15 * time.Millisecond})
	cache.Set("key5", "value5", CacheEntryOptions{expiresAfter: 0})

	time.Sleep(30 * time.Millisecond)

	val, ok := cache.Get("key4")
	if ok {
		t.Errorf("Expected key4 to be expired, but got %v", *val)
	}

	val, ok = cache.Get("key5")
	if !ok || *val != "value5" {
		t.Errorf("Expected key5 to persist, got %v", val)
	}
}
