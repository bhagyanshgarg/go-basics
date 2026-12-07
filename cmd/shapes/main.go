package main

import (
	"fmt"

	"github.com/bhagyanshgarg/go-basics/shapes"
)

func main() {
	door := shapes.Rect{Named: shapes.Named{Name: "door"}, W: 2, H: 1}
	list := []shapes.Shape{
		door,
		shapes.Circle{Named: shapes.Named{Name: "wheel"}, R: 1.5},
		shapes.Triangle{Named: shapes.Named{Name: "sail"}, A: 3, B: 4, C: 5},
	}

	for _, s := range list {
		fmt.Printf("%v: area %.2f, perimeter %.2f\n", s, s.Area(), s.Perimeter())
	}

	fmt.Println(door)
	before := door.Area()
	door.Scale(2)
	fmt.Printf("after Scale(2): %v, area %.2f -> %.2f\n", door, before, door.Area())

	fmt.Println("largest:", shapes.Largest(list))

	for _, sh := range list {
		switch s := sh.(type) {
		case shapes.Rect:
			fmt.Printf("kind: rectangle %q (%.2f x %.2f)\n", s.Name, s.W, s.H)
		case shapes.Circle:
			fmt.Printf("kind: circle %q (radius %.2f)\n", s.Name, s.R)
		case shapes.Triangle:
			fmt.Printf("kind: triangle %q (sides %.0f, %.0f, %.0f)\n", s.Name, s.A, s.B, s.C)
		}
	}
}
