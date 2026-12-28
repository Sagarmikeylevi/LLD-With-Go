package main

import (
	"fmt"
	"sync"
	"time"
)

type Task struct {
	ID   int
	Name string
}

type Result struct {
	TaskID int
	Output string
}

func Run(task Task) Result {
	time.Sleep(50 * time.Millisecond)

	return Result{
		TaskID: task.ID,
		Output: fmt.Sprintf("processed task %d", task.ID),
	}
}

func main() {
	tasks := []Task{{ID: 1, Name: "Task1"}, {ID: 2, Name: "Task2"}, {ID: 3, Name: "Task3"}, {ID: 4, Name: "Task4"}, {ID: 5, Name: "Task5"}}

	var wg sync.WaitGroup
	var mu sync.Mutex
	results := make(map[int]Result)

	for _, task := range tasks {
		wg.Add(1)
		go func(task Task) {
			defer wg.Done()

			result := Run(task)
			mu.Lock()
			defer mu.Unlock()
			results[result.TaskID] = result
		}(task)
	}

	wg.Wait()

	for _, val := range results {
		fmt.Println(val.Output)
	}
}
