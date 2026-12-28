package main

import (
	"fmt"

	"github.com/Sagarmikeylevi/LLD-With-Go/01-go-foundations/02-interfaces/Problems/01_Problem/Solution/shape"
)

func main() {
	c1, err := shape.NewCircle(5)
	if err != nil {
		fmt.Println(err)
	}

	r1, err := shape.NewRectangle(5, 10)
	if err != nil {
		fmt.Println(err)
	}

	shapes := []shape.Shape{c1, r1}

	shape.PrintSummary(shapes)
}
