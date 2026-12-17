package worker

import "fmt"

type Human struct{}

func (h Human) Work() {
	fmt.Println("Human is working")
}

func (h Human) EatLunch() {
	fmt.Println("Human is eating lunch")
}

func (h Human) AttendMeeting() {
	fmt.Println("Human is attending a meeting")
}

func (h Human) ClockIn() {
	fmt.Println("Human clocked in")
}

func (h Human) ClockOut() {
	fmt.Println("Human clocked out")
}
