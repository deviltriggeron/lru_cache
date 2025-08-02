package cache

import (
	"sync"
)

type cache[K comparable, V any] struct {
	capacity int
	mu       sync.Mutex
	m        *omap[K, V]
}
