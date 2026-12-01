// Package day01 contains the solutions for Day 1 of the Advent of Code challenge.
package day01

import (
	"fmt"

	"advent-of-code-2026/helpers"
)

type Entry struct {
	ID    int
	Count int
}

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

	result2, err := part2(input)
	if err != nil {
		return err
	}
	fmt.Println("Part 2 result:", result2)

	return nil
}

func part1(input []string) (int, error) {
	numbers, err := helpers.ConvertStringSliceToIntSlice(input)
	if err != nil {
		return 0, err
	}

	counts := make(map[int]int)

	for _, element := range numbers {
		counts[element]++
	}

	top := topAndBottomThree(counts, false)
	result := 1

	for i := range top {
		result *= top[i].ID
	}

	return result, nil
}

func part2(input []string) (int, error) {
	numbers, err := helpers.ConvertStringSliceToIntSlice(input)
	if err != nil {
		return 0, err
	}

	counts := make(map[int]int)

	for _, element := range numbers {
		counts[element]++
	}

	least := topAndBottomThree(counts, true)

	result := 1
	for i := range least {
		result *= least[i].ID
	}
	// fmt.Println("Result of part 1:", result)

	return result, nil

}

// topAndBottomThree returns the top three or bottom (controled by the given bool) three entries from the given slice of numbers.
func topAndBottomThree(numbers map[int]int, bottom bool) (top []Entry) {
	for ID, count := range numbers {
		entry := Entry{ID, count}

		i := 0
		if bottom {
			for i < len(top) && top[i].Count <= count {
				i++
			}
		} else {
			for i < len(top) && top[i].Count >= count {
				i++
			}
		}

		if i < 3 {
			top = append(top, Entry{})

			copy(top[i+1:], top[i:])
			top[i] = entry

			if len(top) > 3 {
				top = top[:3]
			}
		}
	}
	return top
}
