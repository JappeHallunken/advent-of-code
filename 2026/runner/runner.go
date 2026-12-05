// Package runner contains the shared execution logic for Advent of Code days.
package runner

import (
	"fmt"

	"advent-of-code-2026/helpers"
)

func Run(day int, solve func(string) error) error {
	path := fmt.Sprintf("./day%02d/input", day)
	input, err := helpers.ReadFileToString(path)
	if err != nil {
		return err
	}

	return solve(input)
}
