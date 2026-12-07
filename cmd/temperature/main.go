package main

import (
	"fmt"
	"os"
	"strconv"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("usage: temperature <celsius>")
		os.Exit(1)
	}
	c, err := strconv.ParseFloat(os.Args[1], 64)
	if err != nil {
		fmt.Printf("Sorry, %q is not a valid number. Please enter a Celsius value like 37.\n", os.Args[1])
		os.Exit(1)
	}
	fmt.Printf("%.2f\n", c*9/5+32)
}
