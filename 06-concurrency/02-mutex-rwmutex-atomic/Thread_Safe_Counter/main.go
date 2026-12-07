package main

import (
	"fmt"
	"sync"
)

type SafeCounter struct {
	value int
	mu    sync.RWMutex
}

func (s *SafeCounter) Increment() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.value++
}

func (s *SafeCounter) Decrement() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.value--
}

func (s *SafeCounter) Value() int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.value
}

func main() {
	var wg sync.WaitGroup

	sc := &SafeCounter{}

	for i := 1; i <= 500; i++ {
		wg.Add(1)

		go func() {
			defer wg.Done()
			sc.Increment()
		}()
	}

	for i := 1; i <= 500; i++ {
		wg.Add(1)

		go func() {
			defer wg.Done()
			sc.Decrement()
		}()
	}

	wg.Wait()

	fmt.Println(sc.Value())
}
