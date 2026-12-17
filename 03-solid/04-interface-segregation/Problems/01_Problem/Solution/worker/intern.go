package worker

import "fmt"

type Intern struct{}

func (i Intern) Work() {
	fmt.Println("Intern is working")
}

func (i Intern) EatLunch() {
	fmt.Println("Intern is eating lunch")
}
