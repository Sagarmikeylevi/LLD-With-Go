package main

import (
	"fmt"
	"sync"
	"time"
)

type Order struct {
	ID    int
	Price float64
}

type DiscountedOrder struct {
	ID         int
	Original   float64
	Discounted float64
}

const DISCOUNTRATE = 0.10

func orderSource(orders []Order) <-chan Order {
	out := make(chan Order, len(orders))
	for _, order := range orders {
		out <- order
	}
	close(out)
	return out
}

func applyDiscount(id int, in <-chan Order) <-chan DiscountedOrder {
	out := make(chan DiscountedOrder)
	go func() {
		for order := range in {
			fmt.Printf("worker %d processing order %d\n", id, order.ID)
			time.Sleep(50 * time.Millisecond)
			out <- DiscountedOrder{
				ID:         order.ID,
				Original:   order.Price,
				Discounted: order.Price * (1 - DISCOUNTRATE),
			}
		}
		close(out)
	}()
	return out
}

func fanOut(in <-chan Order, numWorkers int) []<-chan DiscountedOrder {
	channels := make([]<-chan DiscountedOrder, numWorkers)
	for w := 0; w < numWorkers; w++ {
		channels[w] = applyDiscount(w+1, in)
	}
	return channels
}

func fanIn(channels ...<-chan DiscountedOrder) <-chan DiscountedOrder {
	var wg sync.WaitGroup
	merged := make(chan DiscountedOrder)

	forward := func(ch <-chan DiscountedOrder) {
		defer wg.Done()
		for discountedOrder := range ch {
			merged <- discountedOrder
		}
	}

	wg.Add(len(channels))
	for _, channel := range channels {
		go forward(channel)
	}

	go func() {
		wg.Wait()
		close(merged)
	}()

	return merged
}

func main() {
	orders := []Order{
		{1, 120.0},
		{2, 450.0},
		{3, 89.99},
		{4, 300.0},
		{5, 15.50},
		{6, 999.0},
		{7, 220.0},
		{8, 67.0},
		{9, 540.0},
	}

	in := orderSource(orders)
	workerChannels := fanOut(in, 3)
	results := fanIn(workerChannels...)

	for order := range results {
		fmt.Printf("Order #%d: %.2f → %.2f\n", order.ID, order.Original, order.Discounted)
	}
}
