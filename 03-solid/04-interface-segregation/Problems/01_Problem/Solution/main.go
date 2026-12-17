package main

import (
	"fmt"

	"github.com/Sagarmikeylevi/LLD-With-Go/03-solid/04-interface-segregation/Problems/01_Problem/Solution/worker"
)

func StartWork(w worker.Worker) {
	w.Work()
}

func RunShift(w worker.HumanWorker) {
	w.ClockIn()
	w.Work()
	w.EatLunch()
	w.AttendMeeting()
	w.ClockOut()
}

func main() {
	human := worker.Human{}
	robot := worker.Robot{}
	intern := worker.Intern{}

	fmt.Println("--- StartWork ---")
	StartWork(human)
	StartWork(robot)
	StartWork(intern)

	fmt.Println("\n--- RunShift ---")
	RunShift(human)

	fmt.Println("\n--- Maintenance ---")
	robot.Maintenance()
}
