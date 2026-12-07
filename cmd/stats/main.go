package main

import "fmt"

func sum(nums ...int) int {
	total := 0
	for _, n := range nums {
		total += n
	}
	return total
}

func stats(nums ...int) (min, max int) {
	if len(nums) == 0 {
		return 0, 0
	}
	min, max = nums[0], nums[0]
	for _, n := range nums[1:] {
		if n < min {
			min = n
		}
		if n > max {
			max = n
		}
	}
	return
}

func main() {
	defer fmt.Println("done")

	fmt.Println("sum(1, 2, 3) =", sum(1, 2, 3))
	s := []int{10, 20, 30, 40}
	fmt.Println("sum(s...) =", sum(s...))

	lo, hi := stats(4, 9, 2)
	fmt.Println("stats(4, 9, 2): min", lo, "max", hi)
	lo, hi = stats(s...)
	fmt.Println("stats(s...): min", lo, "max", hi)
}
