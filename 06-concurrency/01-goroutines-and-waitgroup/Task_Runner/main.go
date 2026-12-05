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

func Run(task Task) {
	time.Sleep(50 * time.Millisecond)

	fmt.Printf("task %d (%s) done\n", task.ID, task.Name)
}

func main() {
	tasks := []Task{{ID: 1, Name: "Task1"}, {ID: 2, Name: "Task2"}, {ID: 3, Name: "Task3"}, {ID: 4, Name: "Task4"}, {ID: 5, Name: "Task5"}}

	var wg sync.WaitGroup

	for _, task := range tasks {
		wg.Add(1)
		go func(task Task) {
			defer wg.Done()

			Run(task)
		}(task)
	}

	wg.Wait()

	fmt.Println("all tasks complete")
}
