package calc

import (
	"errors"
	"testing"
)

func TestDivideByZero(t *testing.T) {
	_, err := Divide(1, 0)
	if !errors.Is(err, ErrDivideByZero) {
		t.Fatalf("want ErrDivideByZero, got %v", err)
	}
}

func TestInputError(t *testing.T) {
	_, err := Calculate("abc", "+", "1")
	var ie *InputError
	if !errors.As(err, &ie) || ie.Value != "abc" {
		t.Fatalf("want InputError for abc, got %v", err)
	}
}

func TestCalculate(t *testing.T) {
	if got, _ := Calculate("10", "/", "3"); got != 3.33 {
		t.Errorf("got %v, want 3.33", got)
	}
	if _, err := Calculate("1", "%", "2"); !errors.Is(err, ErrUnknownOperator) {
		t.Errorf("want ErrUnknownOperator, got %v", err)
	}
}
