package pokecache

import (
	"fmt"
	"sync"
	"time"
)

type cacheEntry struct {
	createdAt time.Time
	val       []byte
}

type Cache struct {
	cache    map[string]cacheEntry
	interval time.Duration
	mu       *sync.Mutex
	stopCh   chan struct{}
}

func (c *Cache) Add(key string, val []byte) {
	c.mu.Lock()
	defer c.mu.Unlock()
	timeCreated := time.Now()
	cEntry := cacheEntry{
		createdAt: timeCreated,
		val:       val,
	}
	c.cache[key] = cEntry
}

func (c *Cache) Get(key string) ([]byte, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	entry, found := c.cache[key]
	if !found {
		return []byte{}, found
	}
	return entry.val, found
}

func (c *Cache) reapCache() {
	currentTime := time.Now()
	c.mu.Lock()
	defer c.mu.Unlock()
	for key, value := range c.cache {
		oldTime := value.createdAt
		if currentTime.After(oldTime.Add(c.interval)) {
			delete(c.cache, key)
		}

	}
}

func (c *Cache) reapLoop() {
	ticker := time.NewTicker(c.interval)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			c.reapCache()
		case <-c.stopCh:
			return
		}
	}
}

func (c *Cache) Stop() {
	close(c.stopCh)
}

func (c *Cache) PrintContents() {
	for key, _ := range c.cache {
		fmt.Println(key)
	}
}

func NewCache(interval time.Duration) *Cache {

	cache := &Cache{
		cache:    make(map[string]cacheEntry),
		interval: interval,
		mu:       &sync.Mutex{},
		stopCh:   make(chan struct{}),
	}

	go cache.reapLoop()

	return cache
}
