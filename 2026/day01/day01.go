// Package day01 contains the solutions for Day 1 of the Advent of Code challenge.
package day01

import (
	"fmt"

	"advent-of-code-2026/helpers"
)

func Run() error {
	input, err := helpers.ReadFileToString("./day01/input")
	if err != nil {
		return err
	}

	fmt.Printf("Puzzle 1: %v ||| Puzzle 2: %v\n", Part1(input), Part2(input))
	return nil
}

func Part1(input []string) int {
	return 0
}

func Part2(input []string) int {
	return 0
}
