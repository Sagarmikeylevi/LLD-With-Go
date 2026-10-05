package shape

import "fmt"

type Shape interface {
	Area() float64
	Perimeter() float64
}

func PrintSummary(shapes []Shape) {
	for _, s := range shapes {
		fmt.Println("AREA: ", s.Area())
		fmt.Println("PERIMETER: ", s.Perimeter())
	}
}
