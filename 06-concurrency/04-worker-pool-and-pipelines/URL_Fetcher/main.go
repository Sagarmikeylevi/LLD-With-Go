package main

import (
	"fmt"
	"sync"
	"time"
)

type Task struct {
	ID  int
	URL string
}

type FetchResult struct {
	TaskID int
	Body   string
}

func taskSource(tasks []Task) <-chan Task {
	out := make(chan Task, len(tasks))
	for _, task := range tasks {
		out <- task
	}
	close(out)
	return out
}

func fetchWorker(id int, tasks <-chan Task, results chan<- FetchResult, wg *sync.WaitGroup) {
	defer wg.Done()
	for task := range tasks {
		fmt.Printf("worker %d processing task %d\n", id, task.ID)
		time.Sleep(20 * time.Millisecond)
		results <- FetchResult{
			TaskID: task.ID,
			Body:   fmt.Sprintf("response from %s", task.URL),
		}
	}
}

func main() {
	numOfTasks := 12
	numOfWorkers := 3

	tasks := make([]Task, numOfTasks)
	for i := 1; i <= numOfTasks; i++ {
		tasks[i-1] = Task{ID: i, URL: fmt.Sprintf("url-%d", i)}
	}

	var wg sync.WaitGroup
	taskChannel := taskSource(tasks)
	results := make(chan FetchResult, numOfTasks)

	wg.Add(numOfWorkers)
	for w := 1; w <= numOfWorkers; w++ {
		go fetchWorker(w, taskChannel, results, &wg)
	}

	go func() {
		wg.Wait()
		close(results)
	}()

	for result := range results {
		fmt.Printf("Task #%d: %s\n", result.TaskID, result.Body)
	}
}
