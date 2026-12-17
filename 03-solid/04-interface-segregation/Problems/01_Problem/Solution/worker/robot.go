package worker

import "fmt"

type Robot struct{}

func (r Robot) Work() {
	fmt.Println("Robot is working")
}

func (r Robot) Maintenance() {
	fmt.Println("Robot is under maintenance")
}
