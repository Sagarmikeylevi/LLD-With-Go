package main

import (
	"context"
	"fmt"
)

func generate(ctx context.Context) <-chan int {
	out := make(chan int)
	num := 1
	go func() {
		defer close(out)
		for {
			select {
			case <-ctx.Done():
				return
			case out <- num:
				num++
			}
		}
	}()
	return out
}

func square(ctx context.Context, in <-chan int) <-chan int {
	out := make(chan int)
	go func() {
		defer close(out)
		for {
			select {
			case <-ctx.Done():
				return
			case num := <-in:
				out <- num * num
			}
		}
	}()
	return out
}

func main() {
	ctx, cancel := context.WithCancel(context.Background())

	in := generate(ctx)
	squares := square(ctx, in)

	count := 0
	for square := range squares {
		fmt.Println(square)
		count++
		if count == 3 {
			cancel()
			break
		}
	}
	fmt.Println("pipeline cancelled:", ctx.Err())
}
