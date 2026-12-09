// Package day08 contains the solution for Advent of Code 2026, Day 8.
package day08

import (
	"advent-of-code-2026/day07"
	"fmt"
	"math"
	"strings"
)

const part2Offset = 100_000_000_000_000

type parameter struct {
	Seed   string
	Start  int
	Length int
}

func Solve(input string) error {

	p, err := parseInput(input)
	if err != nil {
		return err
	}
	result1, err := part1(p)
	if err != nil {
		return err
	}
	fmt.Printf("Part 1: %s\n", result1)
	// result1, result2 := part1(input), part2(input)

	result2, err := part2(p)
	if err != nil {
		return err
	}
	fmt.Printf("Part 2: %s\n", result2)
	return nil
}

func parseInput(input string) (p parameter, err error) {

	for line := range strings.SplitSeq(input, "\n") {
		if s, ok := strings.CutPrefix(line, "Seed: "); ok {
			p.Seed = s
		}
		if start, ok := strings.CutPrefix(line, "Password start: "); ok {
			p.Start = day07.Atoi(start)
		}
		if l, ok := strings.CutPrefix(line, "Password length: "); ok {
			p.Length = day07.Atoi(l)
		}
	}
	if p.Seed == "" || p.Start == 0 || p.Length == 0 {
		return p, fmt.Errorf("invalid input: %s", input)
	}
	return p, nil
}

func reverseString(seed string) string {

	runes := []rune(seed)
	for i, j := 0, len(runes)-1; i < j; i, j = i+1, j-1 {
		runes[i], runes[j] = runes[j], runes[i]
	}
	return string(runes)
}

func part1(p parameter) (string, error) {
	seed := p.Seed
	start := p.Start
	length := p.Length

	i := 1
	for len(seed) < start+length {

		cStart := i - 1
		cEnd := cStart + i

		s := reverseString(seed[cStart:cEnd])
		seed = seed + s
		i++

		// fmt.Printf("i: %d, Len: %d \n", i, len(seed))
	}
	result := seed[start-1 : start+length-1]
	return result, nil
}

func part2(p parameter) (string, error) {
	// we need to find a way to backtrack a rune by its index in the final string to its index in the original seed string.

	// Add the offset to the start position
	p.Start += part2Offset
	// fmt.Printf("Part 2: Start position after offset: %v\n", part2Offset)
	// fmt.Printf("Part 2: Start position after offset: %v\n", p)

	result := password(p)
	return result, nil
}

func charAt(seed string, pos int64) rune {
	seedRunes := []rune(seed)
	m := int64(len(seedRunes))

	for pos > m {
		x := pos - m

		n := int64((math.Sqrt(float64(1+8*x)) - 1) / 2)

		for n*(n+1)/2 < x {
			n++
		}
		for n > 0 && (n-1)*n/2 >= x {
			n--
		}

		previousLength := m + (n-1)*n/2
		j := pos - previousLength

		pos = 2*n - j
	}

	return seedRunes[pos-1]
}

func password(p parameter) string {
	result := make([]rune, p.Length)

	for i := range result {
		result[i] = charAt(p.Seed, int64(p.Start+i))
	}

	return string(result)
}
