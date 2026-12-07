// Package calc provides basic arithmetic with errors callers can inspect.
package calc

import (
	"errors"
	"fmt"
	"math"
	"strconv"
)

// ErrDivideByZero is wrapped by Divide; test for it with errors.Is.
var ErrDivideByZero = errors.New("cannot divide by zero")

// ErrUnknownOperator is returned by Calculate for an unsupported operator.
var ErrUnknownOperator = errors.New("unknown operator")

// InputError reports an operand that could not be parsed; read it with errors.As.
type InputError struct {
	Value string
}

func (e *InputError) Error() string {
	return fmt.Sprintf("invalid number %q", e.Value)
}

func Add(a, b float64) float64 { return a + b }
func Sub(a, b float64) float64 { return a - b }
func Mul(a, b float64) float64 { return a * b }

func Divide(a, b float64) (float64, error) {
	if b == 0 {
		return 0, fmt.Errorf("calc.Divide(%v, %v): %w", a, b, ErrDivideByZero)
	}
	return a / b, nil
}

// ParseOperand converts s to a number, returning *InputError on failure.
func ParseOperand(s string) (float64, error) {
	v, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return 0, &InputError{Value: s}
	}
	return v, nil
}

// Calculate evaluates "a op b" given as strings; the result is rounded to 2 decimals.
func Calculate(a, op, b string) (float64, error) {
	x, err := ParseOperand(a)
	if err != nil {
		return 0, err
	}
	y, err := ParseOperand(b)
	if err != nil {
		return 0, err
	}

	switch op {
	case "+":
		return round2(Add(x, y)), nil
	case "-":
		return round2(Sub(x, y)), nil
	case "*", "x":
		return round2(Mul(x, y)), nil
	case "/":
		res, err := Divide(x, y)
		if err != nil {
			return 0, err
		}
		return round2(res), nil
	default:
		return 0, fmt.Errorf("calc.Calculate(%q): %w", op, ErrUnknownOperator)
	}
}

// round2 is unexported: only code inside package calc can call it.
func round2(v float64) float64 {
	return math.Round(v*100) / 100
}
