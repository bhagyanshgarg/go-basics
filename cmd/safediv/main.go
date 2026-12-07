package main

import (
	"errors"
	"fmt"
)

func divide(a, b float64) (float64, error) {
	if b == 0 {
		return 0, errors.New("cannot divide by zero")
	}
	return a / b, nil
}

func main() {
	pairs := [][2]float64{{10, 4}, {7, 0}}
	for _, p := range pairs {
		result, err := divide(p[0], p[1])
		if err != nil {
			fmt.Println("error:", err)
			continue
		}
		fmt.Printf("%.2f / %.2f = %.2f\n", p[0], p[1], result)
	}
}
