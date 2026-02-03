package pokecache

import (
	"sync"
	"time"
)

type Cache struct {
	cache map[string]cacheEntry
	mu *sync.Mutex
}

type cacheEntry struct {
	createdAt time.Time
	val []byte
}

func (c *Cache) reapLoop(interval time.Duration) {
	go func() {
		ticker := time.NewTicker(interval)
		for t := range ticker.C {
			c.mu.Lock()
			for key, entry := range c.cache {
				if t.Sub(entry.createdAt) > interval {
					delete(c.cache, key)
				}
			}
			c.mu.Unlock()
		}
	}()
}

func NewCache(interval time.Duration) (*Cache) {
	cacheMap := make(map[string]cacheEntry)
	mu := &sync.Mutex{}
	cache := Cache{ cache: cacheMap, mu: mu }
	cache.reapLoop(interval)

	return &cache
}

func (c *Cache) Add(key string, val []byte) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.cache[key] = cacheEntry{ createdAt: time.Now(), val: val }
}

func (c *Cache) Get(key string) ([]byte, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	
	elem, ok := c.cache[key];
	if !ok {
		return []byte{}, false
	}

	return elem.val, true
}

