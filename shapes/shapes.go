// Package shapes models simple geometric shapes behind a common interface.
package shapes

import (
	"fmt"
	"math"
)

// Shape is satisfied implicitly by any type with these two methods.
type Shape interface {
	Area() float64
	Perimeter() float64
}

// Named is embedded in every shape; its Name field is promoted.
type Named struct {
	Name string
}

type Rect struct {
	Named
	W, H float64
}

type Circle struct {
	Named
	R float64
}

type Triangle struct {
	Named
	A, B, C float64 // side lengths
}

func (r Rect) Area() float64      { return r.W * r.H }
func (r Rect) Perimeter() float64 { return 2 * (r.W + r.H) }
func (r Rect) String() string     { return fmt.Sprintf("Rect %q %.2f x %.2f", r.Name, r.W, r.H) }

// Scale multiplies both sides by f. It needs a pointer receiver: a value
// receiver would get a copy of the Rect, so the change would be lost when
// the method returns and the caller's Rect would stay the same size.
func (r *Rect) Scale(f float64) {
	r.W *= f
	r.H *= f
}

func (c Circle) Area() float64      { return math.Pi * c.R * c.R }
func (c Circle) Perimeter() float64 { return 2 * math.Pi * c.R }
func (c Circle) String() string     { return fmt.Sprintf("Circle %q r=%.2f", c.Name, c.R) }

func (t Triangle) Area() float64 {
	s := t.Perimeter() / 2
	return math.Sqrt(s * (s - t.A) * (s - t.B) * (s - t.C))
}
func (t Triangle) Perimeter() float64 { return t.A + t.B + t.C }
func (t Triangle) String() string {
	return fmt.Sprintf("Triangle %q %.2f/%.2f/%.2f", t.Name, t.A, t.B, t.C)
}

// Largest returns the shape with the biggest area, or nil for an empty slice.
func Largest(shapes []Shape) Shape {
	var best Shape
	for _, s := range shapes {
		if best == nil || s.Area() > best.Area() {
			best = s
		}
	}
	return best
}
