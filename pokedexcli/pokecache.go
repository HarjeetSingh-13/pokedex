package pokedexcli

import (
	"sync"
	"time"
)

type Cache struct {
	Cache map[string]CacheEntry
	mu    *sync.Mutex
}

type CacheEntry struct {
	CreatedAt time.Time
	Val       []byte
}

func NewCache(duration time.Duration) *Cache {
	cache := &Cache{
		Cache: make(map[string]CacheEntry),
		mu:    &sync.Mutex{},
	}
	go cache.reapLoop(duration)
	return cache
}

func (c *Cache) Add(key string, val []byte) {
	c.mu.Lock()
	defer c.mu.Unlock()
	entry := CacheEntry{
		CreatedAt: time.Now(),
		Val:       val,
	}
	c.Cache[key] = entry
}

func (c *Cache) Get(key string) ([]byte, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	val, ok := c.Cache[key]
	if !ok {
		return nil, ok
	}
	val.CreatedAt = time.Now()
	c.Cache[key] = val
	return val.Val, ok
}

func (c *Cache) reapLoop(duration time.Duration) {
	ticker := time.NewTicker(duration)
	defer ticker.Stop()
	for range ticker.C {
		for key, val := range c.Cache {
			if time.Since(val.CreatedAt) > duration {
				go func() {
					c.mu.Lock()
					defer c.mu.Unlock()
					delete(c.Cache, key)
				}()
			}
		}
	}
}
