package shapes

import (
	"fmt"
	"math"
)

// Shape defines geometric operations for 2D shapes.
type Shape interface {
	Area() float64
	Perimeter() float64
}

// Rectangle represents a rectangle with Width and Height.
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

// Circle represents a circle with Radius.
type Circle struct {
	Radius float64
}

func (c Circle) Area() float64 {
	return math.Pi * c.Radius * c.Radius
}

func (c Circle) Perimeter() float64 {
	return 2 * math.Pi * c.Radius
}

// Square represents a square with Side.
type Square struct {
	Side float64
}

func (s Square) Area() float64 {
	return s.Side * s.Side
}

func (s Square) Perimeter() float64 {
	return 4 * s.Side
}

// Triangle represents a triangle with three sides.
type Triangle struct {
	SideA float64
	SideB float64
	SideC float64
}

// Area calculates the triangle's area using Heron's formula.
func (t Triangle) Area() float64 {
	semiPerimeter := t.Perimeter() / 2
	return math.Sqrt(semiPerimeter * (semiPerimeter - t.SideA) * (semiPerimeter - t.SideB) * (semiPerimeter - t.SideC))
}

func (t Triangle) Perimeter() float64 {
	return t.SideA + t.SideB + t.SideC
}

// RunDemo creates a slice of shapes and prints their type, area, and perimeter.
func RunDemo() {
	fmt.Println("\n=== Shapes & Interfaces ===")
	shapeList := []Shape{
		Rectangle{Width: 3, Height: 4},
		Circle{Radius: 1},
		Square{Side: 2},
		Triangle{SideA: 3, SideB: 4, SideC: 5},
	}

	for _, sh := range shapeList {
		fmt.Printf("%-10T area: %.2f  perimeter: %.2f\n", sh, sh.Area(), sh.Perimeter())
	}
}
