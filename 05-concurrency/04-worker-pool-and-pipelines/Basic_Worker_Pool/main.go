package main

import (
	"fmt"
	"math/rand"
	"sync"
	"time"
)

type Job struct {
	ID    int
	Value int
}

type Result struct {
	JobID  int
	Output int
}

func worker(id int, jobs <-chan Job, results chan<- Result, wg *sync.WaitGroup) {
	defer wg.Done()
	for job := range jobs {
		result := Result{
			JobID:  job.ID,
			Output: job.Value * job.Value,
		}
		time.Sleep(10 * time.Millisecond)
		results <- result
	}
	fmt.Printf("Worker-%d is working\n", id)
}

func main() {
	JobCount := 20
	WorkerCount := 4

	jobs := make(chan Job, JobCount)
	results := make(chan Result, JobCount)

	var wg sync.WaitGroup
	wg.Add(WorkerCount)
	for w := 1; w <= WorkerCount; w++ {
		go worker(w, jobs, results, &wg)
	}

	for j := 1; j <= JobCount; j++ {
		job := Job{
			ID:    j,
			Value: rand.Intn(10) + 1,
		}
		jobs <- job
	}
	close(jobs)

	go func() {
		wg.Wait()
		close(results)
	}()

	for result := range results {
		fmt.Printf("JobId: %d | Output: %d\n", result.JobID, result.Output)
	}
}
