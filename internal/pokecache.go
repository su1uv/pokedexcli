package internal

import (
	"sync"
	"time"
)

type Cache struct {
	entries map[string]cacheEntry
	mux     sync.Mutex
}

type cacheEntry struct {
	createdAt time.Time
	val       []byte
}

func NewCache(duration time.Duration) *Cache {
	c := Cache{entries: make(map[string]cacheEntry)}
	go c.reapLoop(duration)
	return &c
}

func (c *Cache) Add(key string, val []byte) {
	c.mux.Lock()

	c.entries[key] = cacheEntry{
		createdAt: time.Now(),
		val:       val,
	}
	c.mux.Unlock()
}

func (c *Cache) Get(key string) ([]byte, bool) {
	c.mux.Lock()
	entry, ok := c.entries[key]
	defer c.mux.Unlock()
	if !ok {
		return []byte{}, false
	}

	return entry.val, true
}

func (c *Cache) reapLoop(interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for t := range ticker.C {

		c.mux.Lock()
		for k, v := range c.entries {
			if t.Sub(v.createdAt) > interval {
				delete(c.entries, k)
			}
		}
		c.mux.Unlock()
	}
}
