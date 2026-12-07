package main

import (
	"errors"
	"fmt"
	"os"

	"github.com/bhagyanshgarg/go-basics/calc"
)

func main() {
	if len(os.Args) != 4 {
		fmt.Println("usage: calc <a> <+|-|x|/> <b>   (use x or \"*\" for multiply)")
		os.Exit(1)
	}

	result, err := calc.Calculate(os.Args[1], os.Args[2], os.Args[3])
	if err != nil {
		var ie *calc.InputError
		switch {
		case errors.Is(err, calc.ErrDivideByZero):
			fmt.Println("cannot divide by zero")
		case errors.As(err, &ie):
			fmt.Printf("%q is not a number\n", ie.Value)
		case errors.Is(err, calc.ErrUnknownOperator):
			fmt.Println("unknown operator; use + - x /")
		default:
			fmt.Println("error:", err)
		}
		os.Exit(1)
	}
	fmt.Println(result)
}
