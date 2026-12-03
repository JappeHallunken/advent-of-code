package day03

import (
	"advent-of-code-2026/helpers"
	"fmt"
	"strings"
)

type Forest [][]bool

func Run(day int) error {
	path := fmt.Sprintf("./day%02d/input", day)
	input, err := helpers.ReadFileToString(path)
	if err != nil {
		return err
	}
	result1, err := part1(input)
	if err != nil {
		return err
	}
	fmt.Println("Part 1 result:", result1)
	return nil
}

func part1(input string) (int, error) {
	forest, err := mapForest(input)
	if err != nil {
		return -1, err
	} 
	count := forest.CountSquares()
	return count, nil
}

func mapForest(input string) (Forest, error) {
	lines := strings.Split(strings.TrimSpace(input), "\n")

	height := len(lines)
	width := len(lines[0])

	forest := make(Forest, height)

	for i := range forest {
		forest[i] = make([]bool, width)
	}

	x, y := 0, 0
	for _, r := range input {
		if r != '#' && r != '.' && r != '\n' {
			return nil, fmt.Errorf("invalid character in input: %c", r)
		}
		if r == '\n' {
			y++
			x = 0
			continue
		}

		forest[y][x] = r == '#'
		x++
	}
	return forest, nil
}


func (f Forest) CountSquares() int {
	count := 0

	height := len(f)
	if height == 0 {
		return 0
	}

	width := len(f[0])

	for y := range f {
		for x := range f[y] {
			if !f[y][x] {
				continue
			}

			maxDist := min(height-y-1, width-x-1)

			for d := 1; d <= maxDist; d++ {
				if f[y][x+d] &&
					f[y+d][x] &&
					f[y+d][x+d] {
					count++
				}
			}
		}
	}

	return count
}


