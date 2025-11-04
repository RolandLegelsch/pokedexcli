package pokecache

import (
	"sync"
	"time"
)

type Cache struct {
	entry map[string]cacheEntry
	mtx   *sync.Mutex
}

type cacheEntry struct {
	createdAt time.Time
	val       []byte
}

func NewCache(interval time.Duration) Cache {
	newCache := Cache{
		entry: make(map[string]cacheEntry), // Initialize map
		mtx:   &sync.Mutex{},
	}
	go newCache.reapLoop(interval)
	return newCache
}

func (c *Cache) Add(key string, val []byte) {
	c.mtx.Lock()
	c.entry[key] = cacheEntry{
		val:       val,
		createdAt: time.Now(),
	}
	c.mtx.Unlock()
}

func (c *Cache) Get(key string) ([]byte, bool) {
	c.mtx.Lock()
	defer c.mtx.Unlock()
	result, ok := c.entry[key]
	if !ok {
		return nil, ok
	}
	return result.val, ok
}

func (c *Cache) reapLoop(interval time.Duration) {
	timeTicker := time.NewTicker(interval)
	for range timeTicker.C {
		c.mtx.Lock()
		now := time.Now()
		for k, v := range c.entry {
			if now.Sub(v.createdAt) > interval {
				delete(c.entry, k)

			}
		}
		c.mtx.Unlock()
	}

}
