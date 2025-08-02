package main

import (
	"cache/cache"
	"fmt"
)

func main() {
	cache := cache.CreateCache[string, int](6)
	cache.Set("key", 2)
	cache.Set("key", 22)
	fmt.Println(cache.Get("key"))
}
