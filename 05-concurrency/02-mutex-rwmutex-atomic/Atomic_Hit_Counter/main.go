package main

import (
	"fmt"
	"sync"
	"sync/atomic"
)

var hits atomic.Int64

func RecordHit() {
	hits.Add(1)
}

func HitCount() int64 {
	return hits.Load()
}

func main() {
	var wg sync.WaitGroup

	for i := 0; i < 1000; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			RecordHit()
		}()
	}

	wg.Wait()
	fmt.Println(HitCount())
}
