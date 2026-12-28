package main

import (
	"fmt"
	"math/rand"
	"sync"
)

type Cache struct {
	data map[string]string
	mu   sync.RWMutex
}

func NewCache() *Cache {
	return &Cache{
		data: make(map[string]string),
	}
}

func (c *Cache) Set(key, value string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.data[key] = value
}

func (c *Cache) Get(key string) (string, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	val, exists := c.data[key]
	return val, exists
}

func (c *Cache) Delete(key string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	delete(c.data, key)
}

func main() {
	var wg sync.WaitGroup

	cache := NewCache()

	for i := 1; i <= 10; i++ {
		wg.Add(1)
		go func(index int) {
			defer wg.Done()
			cache.Set(fmt.Sprintf("key-%d", index), fmt.Sprintf("value-%d", index))
		}(i)
	}

	wg.Wait()

	for i := 1; i <= 100; i++ {
		wg.Add(1)
		key := fmt.Sprintf("key-%d", rand.Intn(10)+1)

		go func() {
			defer wg.Done()
			cache.Get(key)
		}()
	}

	wg.Wait()
}
