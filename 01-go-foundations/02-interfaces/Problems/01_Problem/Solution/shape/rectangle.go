package shape

import "fmt"

type Rectangle struct {
	width  float64
	height float64
}

func NewRectangle(w, h float64) (*Rectangle, error) {
	if w <= 0 || h <= 0 {
		return nil, fmt.Errorf("invalid values")
	}

	return &Rectangle{
		width:  w,
		height: h,
	}, nil
}

func (r *Rectangle) Area() float64 {
	return r.width * r.height
}

func (r *Rectangle) Perimeter() float64 {
	return 2 * (r.width + r.height)
}
