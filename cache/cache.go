package cache

import (
	"sync"
)

func CreateCache[K comparable, V any](capacity int) *cache[K, V] {
	return &cache[K, V]{
		capacity: capacity,
		mu:       sync.Mutex{},
		m:        newOmap[K, V](),
	}
}

func (c *cache[K, V]) Set(key K, value V) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if _, exists := c.m.get(key); !exists {
		c.m.moveToFront(key)
		c.m.setFront(key, value)
		return
	}

	if c.m.len() >= c.capacity {
		if lastKey, ok := c.m.lastKey(); ok {
			c.m.delete(lastKey)
		}
	}

	c.m.setFront(key, value)
	c.m.set(key, value)
}

func (c *cache[K, V]) Get(key K) (V, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	val, ok := c.m.get(key)
	if ok {
		c.m.moveToFront(key)
	}
	return val, ok
}

func (c *cache[K, V]) Clear() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.m.clear()
}

func (c *cache[K, V]) Len() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.m.len()
}
