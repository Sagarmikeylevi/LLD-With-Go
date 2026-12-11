package main

import (
	"context"
	"errors"
	"fmt"
	"math/rand"
	"time"
)

func slowFetch(ctx context.Context, url string) (string, error) {
	result := make(chan string, 1)

	go func(url string) {
		time.Sleep(time.Duration(rand.Intn(3)+1) * time.Second)
		result <- fmt.Sprintf("response from %s", url)
	}(url)

	select {
	case body := <-result:
		return body, nil
	case <-ctx.Done():
		return "", ctx.Err()
	}
}

func main() {
	urls := []string{"url-1", "url-2", "url-3"}
	for _, url := range urls {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		res, err := slowFetch(ctx, url)
		cancel()
		if err != nil {
			if errors.Is(err, context.DeadlineExceeded) {
				fmt.Printf("%s: timed out\n", url)
			} else {
				fmt.Printf("%s: error: %v\n", url, err)
			}
		} else {
			fmt.Println(res)
		}
	}
}
