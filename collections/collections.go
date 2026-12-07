// Package collections holds small slice helpers.
package collections

// RotateLeft returns a new slice with s rotated left by n positions.
func RotateLeft(s []int, n int) []int {
	if len(s) == 0 {
		return []int{}
	}
	n %= len(s)
	if n < 0 {
		n += len(s)
	}
	out := make([]int, 0, len(s))
	out = append(out, s[n:]...)
	out = append(out, s[:n]...)
	return out
}

// Unique returns s without duplicates, keeping the first occurrence of each item.
func Unique(s []string) []string {
	seen := make(map[string]bool, len(s))
	out := make([]string, 0, len(s))
	for _, item := range s {
		if !seen[item] {
			seen[item] = true
			out = append(out, item)
		}
	}
	return out
}
