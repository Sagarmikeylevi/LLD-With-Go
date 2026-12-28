package main

import (
	"context"
	"fmt"
	"sync"
	"time"
)

func worker(ctx context.Context, id int, jobs <-chan int) {
	for {
		select {
		case job := <-jobs:
			time.Sleep(100 * time.Millisecond)
			fmt.Printf("worker %d: processing job %d\n", id, job)
		case <-ctx.Done():
			fmt.Printf("worker %d: context cancelled: %v\n", id, ctx.Err())
			return
		}
	}
}

func main() {
	ctx, cancel := context.WithCancel(context.Background())
	jobs := make(chan int, 5)

	var wg sync.WaitGroup

	for w := 1; w <= 2; w++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			worker(ctx, id, jobs)
		}(w)
	}

	for j := 1; j <= 5; j++ {
		jobs <- j
	}

	time.Sleep(300 * time.Millisecond)
	cancel()
	wg.Wait()
}
