package day08

import (
	"testing"
)

const testInput = `Seed: abcde
Password start: 60
Password length: 8`

func TestPart1(t *testing.T) {

	p, err := parseInput(testInput)
	if err != nil {
		t.Fatalf("parseInput returned an error: %v", err)
	}
	t.Run("Part1", func(t *testing.T) {
		result, err := part1(p)
		if err != nil {
			t.Fatalf("part1 returned an error: %v", err)
		}
		expected := "dceacbed"
		if result != expected {
			t.Errorf("part1 returned %q, expected %q", result, expected)
		}
	})

	t.Run("Part2", func(t *testing.T) {
		result, err := part2(p)
		if err != nil {
			t.Fatalf("part2 returned an error: %v", err)
		}
		expected := "edebcaac"
		if result != expected {
			t.Errorf("part2 returned %q, expected %q", result, expected)
		}
	})
}
