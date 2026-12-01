package day01_test

import (
	"github.com/JappeHallunken/advent-of-code/2026/day01"
	"path/filepath"
	"runtime"
	"testing"
)

func TestD1P1(t *testing.T) {

	_, filename, _, _ := runtime.Caller(0) 
	testFile := filepath.Join(filepath.Dir(filename), "./input_test")

	result, err := day01.P1(testFile)
	if err != nil {
		t.Fatalf("D1P1() returned an error: %v", err)
	}

	expected := 3
	if result != expected {
		t.Errorf("expected %d, got %d", expected, result)
	}
}
