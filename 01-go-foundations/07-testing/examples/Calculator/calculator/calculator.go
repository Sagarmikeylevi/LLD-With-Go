package calculator

import "errors"

type Calculator struct{}

func New() *Calculator {
	return &Calculator{}
}

var (
	ErrDivisionByZero = errors.New("division by zero error")
)

func (c Calculator) Add(a, b float64) float64 {
	return a + b
}

func (c Calculator) Subtract(a, b float64) float64 {
	return a - b
}

func (c Calculator) Multiply(a, b float64) float64 {
	return a * b
}

func (c Calculator) Divide(a, b float64) (float64, error) {
	if b == 0 {
		return 0, ErrDivisionByZero
	}

	return (a / b), nil
}
