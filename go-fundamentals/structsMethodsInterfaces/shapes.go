package structsmethodsinterfaces

import "math"

type Shape interface {
	Area() float64
	Perimeter() float64
}

type Rectangle struct {
	Width  float64
	Height float64
}

type Circle struct {
	Radius float64
}

type Triangle struct {
	Base    float64
	SideOne float64
	SideTwo float64
}

func (r Rectangle) Perimeter() float64 {
	return 2 * (r.Width + r.Height)
}

func (r Rectangle) Area() float64 {
	return r.Width * r.Height
}

func (c Circle) Perimeter() float64 {
	return 2 * c.Radius * math.Pi
}

func (c Circle) Area() float64 {
	return math.Pi * c.Radius * c.Radius
}

func (t Triangle) Perimeter() float64 {
	return t.Base + t.SideOne + t.SideTwo
}

func (t Triangle) Area() float64 {
	semiPerimeter := (t.Base + t.SideOne + t.SideTwo) / 2

	return math.Sqrt(
		semiPerimeter *
			(semiPerimeter - t.Base) *
			(semiPerimeter - t.SideOne) *
			(semiPerimeter - t.SideTwo),
	)
}

func (t Triangle) CalcHeight() float64 {
	area := t.Area()

	return (2 * area) / t.Base
}
