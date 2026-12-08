package main

import (
	"fmt"
	"sync"
	"time"
)

func worker(id int, jobs <-chan int, done <-chan struct{}, wg *sync.WaitGroup) {
	defer wg.Done()
	for {
		select {
		case job := <-jobs:
			fmt.Printf("worker <%d>: processing job <%d>\n", id, job)
		case <-done:
			fmt.Printf("worker <%d>: stopping\n", id)
			return
		}
	}
}

func main() {
	jobs := make(chan int, 5)
	done := make(chan struct{})
	var wg sync.WaitGroup

	for i := 1; i <= 2; i++ {
		wg.Add(1)
		go worker(i, jobs, done, &wg)
	}

	for i := 1; i <= 3; i++ {
		jobs <- i
	}
	time.Sleep(50 * time.Millisecond)
	close(done)
	wg.Wait()
}
