package day02

import (
	"testing"
)

var testCases1 = map[string]int{
	"obbvb":  16,
	"roygbv": 11,
	"vbgyor": 30,
	"vvvvvv": 35,
}

func TestPart1(t *testing.T) {
	for input, expected := range testCases1 {
		t.Run(input, func(t *testing.T) {
			result, err := part1(input)
			if err != nil {
				t.Fatalf("part1 returned an error: %v", err)
			}
			if result != expected {
				t.Errorf("part1 = %d; want %d", result, expected)
			}
		})
	}
}

var testCases2 = map[string]int{
	"rybryb":             32,
	"vrvbvg":             33,
	"groovyyoyo":         55,
	"roygbvroygbvroygbv": 103,
}

func TestPart2(t *testing.T) {
	for input, expected := range testCases2 {
		t.Run(input, func(t *testing.T) {
			result, err := part2(input)
			if err != nil {
				t.Fatalf("part2 returned an error: %v", err)
			}
			if result != expected {
				t.Errorf("part2 = %d; want %d", result, expected)
			}
		})
	}
}

func TestPartsRejectInvalidColors(t *testing.T) {
	for _, solve := range []struct {
		name string
		fn   func(string) (int, error)
	}{
		{name: "part1", fn: part1},
		{name: "part2", fn: part2},
	} {
		t.Run(solve.name, func(t *testing.T) {
			if _, err := solve.fn("ro?"); err == nil {
				t.Fatal("expected an error for an invalid waypoint color")
			}
		})
	}
}
