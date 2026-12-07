package day07

import (
	"testing"
)

const testInput = `A is at 10606,13707
B is +17,-161 from A
C is -91,+60 from D
E is at 10379,13888
G is +0,-0 from H
SHOVEL is between F and C
F is at 9960,13817
D is between E and B`

const part2TestInput = `A is between X and B
A is at 0,0
C is -3,-3 from B
C is at 1,1`

func TestSolve(t *testing.T) {
}

func TestPart1(t *testing.T) {
	got, err := part1(testInput)
	if err != nil {
		t.Fatal(err)
	}

	want := Coordinate{X: 10185, Y: 13797}
	if got != want {
		t.Fatalf("part1() = %+v, want %+v", got, want)
	}
}

func TestCoordinateOf(t *testing.T) {
	got, err := coordinateOf(testInput, "D")
	if err != nil {
		t.Fatal(err)
	}

	want := Coordinate{X: 10501, Y: 13717}
	if got != want {
		t.Fatalf("coordinateOf() = %+v, want %+v", got, want)
	}
}

func TestPart2(t *testing.T) {
	got, err := part2(part2TestInput)
	if err != nil {
		t.Fatal(err)
	}

	want := Coordinate{X: -4, Y: -4}
	if got != want {
		t.Fatalf("part2() = %+v, want %+v", got, want)
	}
}
