// Package day04 implements the solution for Day 4 of Advent of Code 2026.
package day04

import (
	"advent-of-code-2026/helpers"
	"fmt"
	"strings"
)

type Barcode string
type Barcodes []Barcode

const allowedColors = "rgbovy"

func Run(day int) error {
	path := fmt.Sprintf("./day%02d/input", day)
	input, err := helpers.ReadFileToString(path)
	if err != nil {
		return err
	}
	// fmt.Println("Input:", input)
	part1Result, err := part1(input)
	if err != nil {
		return err
	}

	fmt.Println("Part 1:", part1Result)

	part2Result, err := part2(input)
	if err != nil {
		return err
	}

	fmt.Println("Part 2:", part2Result)
	return nil
}

func part1(input string) (int, error) {
	lines := strings.Split(strings.TrimSpace(input), "\n")

	part1 := 0

	for _, line := range lines {
		bc := Barcode(line)
		if !bc.isValidColors() {
			return 0, fmt.Errorf("invalid colors in barcode: %s", line)
		}
		part1 += bc.findMinimumInstructions()
	}
	return part1, nil
}

func part2(input string) (int, error) {
	barcode := Barcode(strings.ReplaceAll(input, "\n", ""))
	// fmt.Println("Barcode:", barcode)
	if !barcode.isValidColors() {
		return 0, fmt.Errorf("invalid colors in barcode: %s", input)
	}

	return barcode.findMinimumInstructions(), nil
}
