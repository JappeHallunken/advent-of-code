package day01

import (
	"advent-of-code-2026/helpers"
	"path/filepath"
	"runtime"
	"testing"
)

func TestPart1(t *testing.T) {
	_, filename, _, _ := runtime.Caller(0)
	testFile := filepath.Join(filepath.Dir(filename), "./input_test")
	testNumbers, err := helpers.ReadFileToString(testFile)

	if err != nil {
		t.Fatalf("Failed to read test input file: %v", err)
	}
	
	expected1 := 186276
	expected2 := 193050

	result1, err := part1(testNumbers)
	if err != nil {
		t.Fatalf("part1() returned an error: %v", err)
	}

	result2, err := part2(testNumbers)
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
