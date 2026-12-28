package main

import (
	"fmt"
	"sync"
	"time"
)

type ConnectionPool struct {
	mu       sync.Mutex
	conns    []string
	capacity int
}

func NewConnectionPool(capacity int) *ConnectionPool {
	conns := make([]string, 0, capacity)
	for i := 1; i <= capacity; i++ {
		conns = append(conns, fmt.Sprintf("conn-%d", i))
	}

	return &ConnectionPool{
		conns:    conns,
		capacity: capacity,
	}
}

func (c *ConnectionPool) Acquire() (string, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if len(c.conns) == 0 {
		return "", false
	}

	lastConn := c.conns[len(c.conns)-1]
	c.conns = c.conns[:len(c.conns)-1]

	return lastConn, true
}

func (c *ConnectionPool) Release(conn string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.conns = append(c.conns, conn)
}

func (c *ConnectionPool) Available() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return len(c.conns)
}

func main() {
	pool := NewConnectionPool(5)

	var wg sync.WaitGroup
	for i := 1; i <= 20; i++ {
		wg.Add(1)
		go func(count int) {
			defer wg.Done()
			conn, ok := pool.Acquire()
			fmt.Printf("try=%d connection-%s isConnected-%v\n", count, conn, ok)
			if ok {
				time.Sleep(10 * time.Millisecond)
				pool.Release(conn)
			}
		}(i)
	}

	wg.Wait()
	fmt.Printf("Available Connections - %d\n", pool.Available())
}
