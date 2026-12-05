package day05

import (
	"strings"
	"testing"
)

var testInput = strings.Split(``, "\n")

func TestPart1(t *testing.T) {
	if got, want := part1(testInput), 0; got != want {
		t.Errorf("got %d, want %d", got, want)
	}
}

func TestPart2(t *testing.T) {
	if got, want := part2(testInput), 0; got != want {
		t.Errorf("got %d, want %d", got, want)
	}
}
