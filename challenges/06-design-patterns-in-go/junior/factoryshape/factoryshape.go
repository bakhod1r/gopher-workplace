// Package factoryshape — Gopher Workplace challenge.
package factoryshape

// Shape is what the factory produces.
type Shape interface {
	Area() float64
	Perimeter() float64
	Kind() string
}

// Rect is a rectangle with sides w and h.
type Rect struct{ W, H float64 }

// Area implements Shape.
func (r Rect) Area() float64 {
	// TODO(candidate): area of a rectangle.
	panic("not implemented")
}

// Perimeter implements Shape.
func (r Rect) Perimeter() float64 {
	// TODO(candidate): perimeter of a rectangle.
	panic("not implemented")
}

// Kind implements Shape.
func (r Rect) Kind() string { return "rect" }

// Circle is a circle of radius R.
type Circle struct{ R float64 }

// Area implements Shape.
//
// Use 3.14159 as pi, so the tests can compare exact values.
func (c Circle) Area() float64 {
	// TODO(candidate): area of a circle.
	panic("not implemented")
}

// Perimeter implements Shape.
func (c Circle) Perimeter() float64 {
	// TODO(candidate): circumference of a circle.
	panic("not implemented")
}

// Kind implements Shape.
func (c Circle) Kind() string { return "circle" }

// Pi is the constant the shapes use.
const Pi = 3.14159

// New builds a Shape from a kind and its dimensions.
//
// "rect" uses a and b as the sides; "circle" uses a as the radius and ignores b;
// "square" uses a as the side. Any other kind, or a negative dimension, yields nil.
//
// Examples:
//
//	New("rect", 2, 3)   => Rect{2, 3}
//	New("square", 4, 0) => Rect{4, 4}
//	New("hexagon", 1, 1) => nil
func New(kind string, a, b float64) Shape {
	// TODO(candidate): build the right shape, or nil.
	panic("not implemented")
}

// TotalArea sums the areas of every shape, skipping nils.
func TotalArea(shapes []Shape) float64 {
	// TODO(candidate): sum the areas.
	panic("not implemented")
}
