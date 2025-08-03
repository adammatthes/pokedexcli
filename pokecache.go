package main

import (
	"time"
	"sync"
)

type cacheEntry struct {
	createdAt time.Time
	val []byte
}

type Cache struct {
	entry map[string]cacheEntry
	lock sync.RWMutex
	interval time.Duration
}

func NewCache(interval time.Duration) *Cache {
	myCache := &Cache{}

	myCache.entry = make(map[string]cacheEntry)

	myCache.interval = interval

	go myCache.reapLoop()

	return myCache
}

var cache = &Cache{}

func init() {
	cache = NewCache(10000)
}

func (c *Cache) Add(key string, val []byte) {
	c.lock.Lock()
	c.entry[key] = cacheEntry{createdAt: time.Now(), val: val}
	c.lock.Unlock()
}

func (c *Cache) Get(key string) ([]byte, bool) {
	c.lock.RLock()
	result, ok := c.entry[key]
	c.lock.RUnlock()

	return result.val, ok
}

func (c *Cache) reapLoop() {
	ticker := time.NewTicker(c.interval)
	defer ticker.Stop()

	for {
		<-ticker.C
		c.lock.Lock()
		for k, v := range c.entry {
			if c.interval < time.Since(v.createdAt) {
				delete(c.entry, k)
			}
		}
		c.lock.Unlock()
	}
}
