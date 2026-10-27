package calculator

import (
	"errors"
	"testing"
)

func TestCalculator_BasicOps(t *testing.T) {
	calc := New()
	tests := []struct {
		name           string
		method         func(float64, float64) float64
		a, b, expected float64
	}{
		{"add", calc.Add, 10, 20, 30},
		{"subtract", calc.Subtract, 20, 10, 10},
		{"multiply", calc.Multiply, 5, 6, 30},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.method(tt.a, tt.b)
			if got != tt.expected {
				t.Errorf("got %.2f, want %.2f", got, tt.expected)
			}
		})
	}
}

func TestCalculator_Divide(t *testing.T) {
	calc := New()
	tests := []struct {
		name           string
		a, b, expected float64
	}{
		{"divide_success_whole_number", 10, 2, 5},
		{"divide_success_decimal_result", 15, 2, 7.5},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := calc.Divide(tt.a, tt.b)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tt.expected {
				t.Errorf("got %.2f, want %.2f", got, tt.expected)
			}
		})
	}

	fTests := []struct {
		name     string
		a, b     float64
		expected error
	}{
		{"divide_fail", 10, 0, ErrDivisionByZero},
	}

	for _, tt := range fTests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := calc.Divide(tt.a, tt.b)
			if !errors.Is(err, ErrDivisionByZero) {
				t.Errorf("got %q, want %q", err, tt.expected)
			}
		})
	}
}
