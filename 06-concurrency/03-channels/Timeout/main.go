package main

import (
	"fmt"
	"math/rand"
	"time"
)

func fetchData(ch chan<- string) {
	n := rand.Intn(4)
	time.Sleep(time.Duration(n) * time.Second)
	ch <- "data ready"
}

func main() {
	ch := make(chan string)
	go fetchData(ch)

	select {
	case result := <-ch:
		fmt.Println("received: ", result)
	case <-time.After(2 * time.Second):
		fmt.Println("request timed out")
	}
}
