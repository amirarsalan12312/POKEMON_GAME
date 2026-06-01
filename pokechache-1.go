package main

import (
	"time"
	"sync"
)

type Cache struct {
	URLS map[string]cacheEntry
	mu   sync.RWMutex
}

type cacheEntry struct {
	createdAt time.Time
	val 	  []byte
}

func  NewCache() *Cache {
	cache := &Cache{
		URLS: make(map[string]cacheEntry),
	}

	go cache.reapLoop()

	return cache 
}

func (c *Cache) Add(key string, val []byte) {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.URLS[key] = cacheEntry{
		createdAt: time.Now(),
		val: 	   val,
	}
}

func (c *Cache) Get(key string) ([]byte, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	if newcache, ok := c.URLS[key]; ok != true {
		return nil, ok
	}else {
		return newcache.val, ok
	}
}

func (c *Cache) reapLoop() {
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()

	for range ticker.C { 	
		c.mu.Lock()

		for key, entry := range c.URLS {
			if time.Since(entry.createdAt) > 100*time.Second {
				delete(c.URLS, key)
			}
		}
	c.mu.Unlock()
	}

}

