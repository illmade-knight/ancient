package math_test

import (
	"math"
	"testing"

	mathsvc "fixtureapi/internal/math"
)

func almostEqual(a, b, tolerance float64) bool {
	return math.Abs(a-b) <= tolerance
}

func TestStandardCalculator_Add(t *testing.T) {
	calc := mathsvc.NewCalculator()

	cases := []struct {
		name string
		a    float64
		b    float64
		want float64
	}{
		{name: "positive integers", a: 10, b: 20, want: 30},
		{name: "negative numbers", a: -5, b: -3, want: -8},
		{name: "mixed signs", a: -4.5, b: 2.0, want: -2.5},
		{name: "zeros", a: 0, b: 0, want: 0},
		{name: "decimals", a: 0.1, b: 0.2, want: 0.3},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := calc.Add(tc.a, tc.b)
			if !almostEqual(got, tc.want, 1e-9) {
				t.Fatalf("Add(%v, %v) = %v, want %v", tc.a, tc.b, got, tc.want)
			}
		})
	}
}

func TestStandardCalculator_Multiply(t *testing.T) {
	calc := mathsvc.NewCalculator()

	cases := []struct {
		name string
		a    float64
		b    float64
		want float64
	}{
		{name: "positive integers", a: 6, b: 7, want: 42},
		{name: "negative numbers", a: -2.5, b: -4, want: 10},
		{name: "mixed signs", a: -4, b: 3, want: -12},
		{name: "by zero", a: 42.5, b: 0, want: 0},
		{name: "decimals", a: 1.5, b: 2.5, want: 3.75},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := calc.Multiply(tc.a, tc.b)
			if !almostEqual(got, tc.want, 1e-9) {
				t.Fatalf("Multiply(%v, %v) = %v, want %v", tc.a, tc.b, got, tc.want)
			}
		})
	}
}
