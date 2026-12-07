package collections

import (
	"slices"
	"testing"
)

func TestRotateLeft(t *testing.T) {
	want := []int{3, 4, 5, 1, 2}
	for _, n := range []int{2, 7} {
		if got := RotateLeft([]int{1, 2, 3, 4, 5}, n); !slices.Equal(got, want) {
			t.Errorf("RotateLeft(n=%d) = %v, want %v", n, got, want)
		}
	}
	if got := RotateLeft(nil, 3); len(got) != 0 {
		t.Errorf("empty slice: got %v", got)
	}
}

func TestUnique(t *testing.T) {
	got := Unique([]string{"a", "b", "a", "c", "b"})
	if want := []string{"a", "b", "c"}; !slices.Equal(got, want) {
		t.Errorf("Unique = %v, want %v", got, want)
	}
}
