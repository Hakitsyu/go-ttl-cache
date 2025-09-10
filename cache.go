package main

import (
	"context"
	"sync"
	"time"
)

type CacheEntry[T interface{}] struct {
	value     T
	expiresAt time.Time
}

func (entry *CacheEntry[T]) IsExpired() bool {
	return !entry.expiresAt.IsZero() && !time.Now().Before(entry.expiresAt)
}

type CacheEntryOptions struct {
	expiresAfter time.Duration
}

type CacheOptions struct {
	clearInterval time.Duration
}

type Cache[T interface{}] struct {
	options CacheOptions
	context context.Context
	entries map[string]*CacheEntry[T]
	mutex   sync.RWMutex
}

func (c *Cache[T]) Set(key string, value T, options CacheEntryOptions) {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	var expiresAt time.Time
	if options.expiresAfter > 0 {
		expiresAt = time.Now().Add(options.expiresAfter)
	}

	c.entries[key] = &CacheEntry[T]{value: value, expiresAt: expiresAt}
}

func (c *Cache[T]) Delete(key string) {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	delete(c.entries, key)
}

func (c *Cache[T]) Get(key string) (*T, bool) {
	c.mutex.RLock()
	defer c.mutex.RUnlock()

	if entry, ok := c.entries[key]; ok && !entry.IsExpired() {
		return &entry.value, true
	}

	return nil, false
}

func (c *Cache[T]) clear() {
	ticker := time.NewTicker(c.options.clearInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			c.mutex.Lock()

			for key, entry := range c.entries {
				if entry.IsExpired() {
					delete(c.entries, key)
				}
			}

			c.mutex.Unlock()
		case <-c.context.Done():
			return
		}
	}
}

func NewCache[T interface{}](context context.Context, options CacheOptions) *Cache[T] {
	cache := &Cache[T]{
		context: context,
		options: options,
		mutex:   sync.RWMutex{},
		entries: make(map[string]*CacheEntry[T]),
	}

	go cache.clear()

	return cache
}
