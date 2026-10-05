package shape

import (
	"fmt"
	"math"
)

type Circle struct {
	radius float64
}

func NewCircle(r float64) (*Circle, error) {
	if r <= 0 {
		return nil, fmt.Errorf("invalid radius")
	}
	return &Circle{
		radius: r,
	}, nil
}

func (c *Circle) Area() float64 {
	return math.Pi * (c.radius * c.radius)
}

func (c *Circle) Perimeter() float64 {
	return 2 * math.Pi * c.radius
}
