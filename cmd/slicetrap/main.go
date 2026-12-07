package main

import "fmt"

func main() {
	fmt.Println("-- trap: slice shares the array --")
	arr := [5]int{1, 2, 3, 4, 5}
	s := arr[1:4]
	s[0] = 99
	fmt.Println("arr:", arr)
	fmt.Println("s:  ", s)

	fmt.Println("-- fix: copy into a new slice --")
	arr = [5]int{1, 2, 3, 4, 5}
	c := make([]int, 3)
	copy(c, arr[1:4])
	c[0] = 99
	fmt.Println("arr:", arr)
	fmt.Println("c:  ", c)
}
