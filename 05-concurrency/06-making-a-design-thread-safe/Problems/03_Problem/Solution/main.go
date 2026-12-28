package main

import (
	"fmt"
	"sync"
)

type EventBus struct {
	mu   sync.RWMutex
	subs map[string][]func(string)
}

func NewEventBus() *EventBus {
	return &EventBus{
		subs: make(map[string][]func(string)),
	}
}

func (e *EventBus) Subscribe(event string, fn func(string)) {
	e.mu.Lock()
	defer e.mu.Unlock()

	e.subs[event] = append(e.subs[event], fn)
}

func (e *EventBus) Publish(event string, payload string) error {
	e.mu.RLock()
	fns := make([]func(string), len(e.subs[event]))
	copy(fns, e.subs[event])
	e.mu.RUnlock()

	for _, fn := range fns {
		fn(payload)
	}

	return nil
}

func main() {
	eventBus := NewEventBus()
	var wg sync.WaitGroup

	for i := 1; i <= 3; i++ {
		wg.Add(1)
		go func(index int) {
			defer wg.Done()
			eventBus.Subscribe("order.created", func(s string) {
				fmt.Printf("handler %d: received %s\n", index, s)
			})
		}(i)
	}

	for i := 1; i <= 2; i++ {
		wg.Add(1)
		go func(index int) {
			defer wg.Done()
			eventBus.Subscribe("order.shipped", func(s string) {
				fmt.Printf("handler %d: received %s\n", index, s)
			})
		}(i)
	}

	wg.Wait()

	for i := 1; i <= 5; i++ {
		wg.Add(1)
		go func(index int) {
			defer wg.Done()
			eventBus.Publish("order.created", fmt.Sprintf("order-%d", index))
		}(i)
	}

	for i := 1; i <= 3; i++ {
		wg.Add(1)
		go func(index int) {
			defer wg.Done()
			eventBus.Publish("order.shipped", fmt.Sprintf("shipment-%d", index))
		}(i)
	}

	wg.Wait()
}
