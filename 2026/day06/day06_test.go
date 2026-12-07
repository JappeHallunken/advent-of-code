package day06

import (
	"testing"
)

var testInput = `7-8
6-9,8
1-4,6
5-7,6,2
9-2,4
3-1
8-3`

var testCoordinates = map[Node]Coordinate{
	1: {X: 11, Y: 20},
	2: {X: 10, Y: 22},
	3: {X: 12, Y: 20},
}

const testTarget = Node(7)

func TestPart1(t *testing.T) {
	want := 6
	got, err := part1(testInput)
	if err != nil {
		t.Fatalf("part1 returned error: %v", err)
	}
	if got != want {
		t.Errorf("part1 returned %d, want %d", got, want)
	}
}

func TestPart2(t *testing.T) {
	want := Coordinate{X: 12, Y: 22}
	got, err := part2(testInput, testCoordinates, testTarget)
	if err != nil {
		t.Fatalf("part2 returned error: %v", err)
	}
	if got != want {
		t.Errorf("part2 returned %v, want %v", got, want)
	}
}
