package shapes

import (
	"fmt"
	"math"
)

// s1
type Shape interface {
	Area() float64
	Perimeter() float64
}

// s2
type Rectangle struct {
	Width  float64
	Height float64
}

func (r Rectangle) Area() float64 {
	return r.Width * r.Height
}
func (r Rectangle) Perimeter() float64 {
	return 2 * (r.Width + r.Height)
}

type Circle struct {
	Radius float64
}

func (c Circle) Area() float64 {
	return math.Pi * c.Radius * c.Radius
}

func (c Circle) Perimeter() float64 {
	return 2 * math.Pi * c.Radius
}

type Square struct {
	Side float64
}

func (s Square) Area() float64 {
	return s.Side * s.Side
}

func (s Square) Perimeter() float64 {
	return 4 * s.Side
}

type Triangle struct {
	SideA float64
	SideB float64
	SideC float64
}

func (t Triangle) Area() float64 {
	s := (t.SideA + t.SideB + t.SideC) / 2
	return math.Sqrt(s * (s - t.SideA) * (s - t.SideB) * (s - t.SideC))
}

func (t Triangle) Perimeter() float64 {
	return t.SideA + t.SideB + t.SideC
}

// s3
func PrintShapes() {
	shapesList := []Shape{
		Rectangle{Width: 4, Height: 3},
		Circle{Radius: 1},
		Square{Side: 2},
		Triangle{SideA: 3, SideB: 4, SideC: 5},
	}

	for _, shape := range shapesList {
		var name string

		switch shape.(type) {
		case Rectangle:
			name = "Rectangle"
		case Circle:
			name = "Circle"
		case Square:
			name = "Square"
		case Triangle:
			name = "Triangle"
		}

		fmt.Printf(
			"%s area: %.2f perimeter: %.2f\n",
			name,
			shape.Area(),
			shape.Perimeter(),
		)
	}
}
