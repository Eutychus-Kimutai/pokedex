package cache

import (
	"sync"
	"time"
)

type cacheEntry struct {
	createdAt time.Time
	val       []byte
}

type Cache struct {
	cacheMap map[string]cacheEntry
	mu       sync.RWMutex
	ttl      time.Duration
}

func (c *Cache) Get(key string) ([]byte, bool) {
	c.mu.RLock()
	k, ok := c.cacheMap[key]
	defer c.mu.RUnlock()
	if ok {
		entry := k.val
		return entry, true
	}
	return []byte{}, false
}

func (c *Cache) reapLoop() {
	c.mu.Lock()
	t0 := time.Now()
	entry := c.cacheMap
	for k, v := range entry {
		if c.ttl < t0.Sub(v.createdAt) {
			delete(entry, k)
		}
	}
	defer c.mu.Unlock()
}

func (c *Cache) Add(key string, val []byte) {
	c.mu.Lock()
	if len(val) > 0 {
		pCache := cacheEntry{
			createdAt: time.Now(),
			val:       val,
		}
		c.cacheMap[key] = pCache
	}
	defer c.mu.Unlock()
}
func NewCache(interval time.Duration) *Cache {
	ca := &Cache{cacheMap: make(map[string]cacheEntry), ttl: interval}
	go func() {
		ticker := time.NewTicker(ca.ttl)
		defer ticker.Stop()
		for {
			<-ticker.C
			ca.reapLoop()
		}
	}()
	return ca
}
