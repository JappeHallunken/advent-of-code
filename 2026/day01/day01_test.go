package day01

import (
	"advent-of-code-2026/helpers"
	"testing"
)

func TestPart1(t *testing.T) {
	path := "./input_test"
	testInput, err := helpers.ReadFileToString(path)
	slice := helpers.ReadStringToSlice(testInput)
	if err != nil {
		t.Errorf("Error reading test input file: %v", err)
	}

	tNumbers, err := helpers.ConvertStringSliceToIntSlice(slice)
	if err != nil {
		t.Errorf("Error converting test input to int slice: %v", err)
	}

	expected1 := 186276
	expected2 := 193050

	result1, err := part1(tNumbers)
	if err != nil {
		t.Fatalf("part1() returned an error: %v", err)
	}

	result2, err := part2(tNumbers)
	if err != nil {
		t.Fatalf("part2() returned an error: %v", err)
	}

	if result1 != expected1 {
		t.Errorf("part1() = %d; want %d", result1, expected1)
	}

	if result2 != expected2 {
		t.Errorf("part2() = %d; want %d", result2, expected2)
	}
}
