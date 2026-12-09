package main

import (
	"fmt"
	"sync"
	"time"
)

type Order struct {
	ID     int
	Amount float64
}

type Result struct {
	OrderID  int
	Approved bool
}

// source stage — sends all orders into a channel
func orderSource(orders []Order) <-chan Order {
	out := make(chan Order)
	go func() {
		for _, o := range orders {
			out <- o
		}
		close(out)
	}()
	return out
}

// worker — reads from shared 'in', sends to its own 'out'
func validateWorker(id int, in <-chan Order) <-chan Result {
	out := make(chan Result)
	go func() {
		for order := range in {
			time.Sleep(100 * time.Millisecond) // simulate slow validation
			approved := order.Amount <= 1000
			fmt.Printf("worker %d processed order %d\n", id, order.ID)
			out <- Result{OrderID: order.ID, Approved: approved}
		}
		close(out)
	}()
	return out
}

func fanOut(in <-chan Order, numWorkers int) []<-chan Result {
	workers := make([]<-chan Result, numWorkers)
	for w := 1; w <= numWorkers; w++ {
		workers[w-1] = validateWorker(w, in)
	}
	return workers
}

// fan-in — merges multiple result channels into one
func merge(channels []<-chan Result) <-chan Result {
	var wg sync.WaitGroup
	merged := make(chan Result)

	forward := func(ch <-chan Result) {
		defer wg.Done()
		for r := range ch {
			merged <- r
		}
	}

	wg.Add(len(channels))
	for _, ch := range channels {
		go forward(ch)
	}

	go func() {
		wg.Wait()
		close(merged)
	}()

	return merged
}

func main() {
	orders := []Order{
		{1, 250}, {2, 1500}, {3, 800},
		{4, 200}, {5, 999}, {6, 1200},
	}

	// source
	in := orderSource(orders)

	// fan-out: 3 workers, all reading from the same 'in' channel
	workers := fanOut(in, 3)

	// fan-in: merge all results back into one stream
	results := merge(workers)

	for r := range results {
		status := "APPROVED"
		if !r.Approved {
			status = "REJECTED"
		}
		fmt.Printf("order %d: %s\n", r.OrderID, status)
	}
}
