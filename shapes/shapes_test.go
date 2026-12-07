package shapes

import "testing"

func TestScaleQuadruplesArea(t *testing.T) {
	r := Rect{Named{"door"}, 2, 1}
	before := r.Area()
	r.Scale(2)
	if r.Area() != 4*before {
		t.Errorf("area = %v, want %v", r.Area(), 4*before)
	}
}

func TestLargest(t *testing.T) {
	if Largest(nil) != nil {
		t.Error("Largest(nil) should be nil")
	}
	c := Circle{Named{"wheel"}, 3}
	got := Largest([]Shape{Rect{Named{"door"}, 2, 1}, c, Triangle{Named{"sail"}, 3, 4, 5}})
	if got != Shape(c) {
		t.Errorf("Largest = %v, want %v", got, c)
	}
}
