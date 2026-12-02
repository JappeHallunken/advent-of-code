// Package day02 implements the solution for Day 2 of Advent of Code 2026.
package day02

import (
	"advent-of-code-2026/helpers"
	"fmt"
	"strings"
)

var waypointIndex = map[rune]int{
	'r': 1,
	'o': 2,
	'y': 3,
	'g': 4,
	'b': 5,
	'v': 6,
}
var pattern = "roygbv"

func Run(day int) error {
	path := fmt.Sprintf("./day%02d/input", day)
	input, err := helpers.ReadFileToString(path)
	if err != nil {
		return err
	}
	input = strings.TrimSpace(input)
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

func part1(input string) (int, error) {
	current := 'r'
	count := 0
	for _, target := range input {
		targetIndex, ok := waypointIndex[target]
		if !ok {
			return 0, fmt.Errorf("invalid waypoint color %q", target)
		}

		currentIndex := waypointIndex[current]
		distance := (targetIndex - currentIndex + 6) % 6
		if distance == 0 {
			distance = 6
		}

		count += distance
		current = target
	}

	return count, nil
}

func part2(input string) (int, error) {
	counts := make(map[rune]int, len(waypointIndex))
	for _, color := range input {
		if _, ok := waypointIndex[color]; !ok {
			return 0, fmt.Errorf("invalid waypoint color %q", color)
		}
		counts[color]++
	}

	var rearranged strings.Builder
	rearranged.Grow(len(input))
	fPattern := farthestPattern(pattern)
	// "rvbgyo"

	for _, color := range fPattern {
		rearranged.WriteString(strings.Repeat(string(color), counts[color]))
	}

	return part1(rearranged.String())
}

func farthestPattern(cycle string) string {
	waypoints := []rune(cycle)

	var result strings.Builder
	result.Grow(len(waypoints))

	for offset := range len(waypoints) {
		index := (len(waypoints) - offset) % len(waypoints)
		result.WriteRune(waypoints[index])
	}

	return result.String()
}
