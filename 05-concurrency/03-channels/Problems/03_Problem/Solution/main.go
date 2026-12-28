package main

import (
	"fmt"
	"sync"
	"time"
)

func job(id int, sem chan struct{}) {
	sem <- struct{}{}
	time.Sleep(100 * time.Millisecond)
	fmt.Printf("job <%d> done\n", id)
	<-sem
}

func main() {
	sem := make(chan struct{}, 3)
	var wg sync.WaitGroup

	for i := 1; i <= 10; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			job(id, sem)
		}(i)
	}

	wg.Wait()
}
