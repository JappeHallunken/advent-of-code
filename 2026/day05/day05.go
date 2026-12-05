// Package day05 implements the solution for Day 5 of Advent of Code 2026.
package day05

type Button string
type Buttons []Button

func Solve(input string) error {
	// fmt.Println("Part 1 result:", part1(input))
	// fmt.Println("Part 2 result:", part2(input))
	return nil
}

func part1(input []string) int {
	return 0
}

func part2(input []string) int {
	return 0
}

func isValid(input string) bool {
	switch input {
	case "->", "oct", "bksp":
		return true
	}

	for _, r := range input {
		switch r {
		case '0', '1', '2', '3', '4', '5',
			'6', '7', '8', '9', '*', '/':
			continue
		default:
			return false
		}
	}

	return true
}

func (b Button) appendOrReplace(other Button) Button {
	if b == other {
		return b
	}
	return ""
}
