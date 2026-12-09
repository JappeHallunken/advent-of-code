package main

import (
	"fmt"
	"os"
	"strconv"

	"advent-of-code-2026/day01"
	"advent-of-code-2026/day02"
	"advent-of-code-2026/day03"
	"advent-of-code-2026/day04"
	"advent-of-code-2026/day05"
	"advent-of-code-2026/day06"
	"advent-of-code-2026/day07"
	"advent-of-code-2026/day08"
	"advent-of-code-2026/runner"
)

var days = map[int]func(string) error{
	1: day01.Solve,
	2: day02.Solve,
	3: day03.Solve,
	4: day04.Solve,
	5: day05.Solve,
	6: day06.Solve,
	7: day07.Solve,
	8: day08.Solve,
}

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "usage: go run . <day>")
		os.Exit(2)
	}

	n, err := strconv.Atoi(os.Args[1])
	if err != nil {
		fmt.Fprintf(os.Stderr, "invalid day %q\n", os.Args[1])
		os.Exit(2)
	}

	solve, ok := days[n]
	if !ok {
		fmt.Fprintf(os.Stderr, "day %d not implemented\n", n)
		os.Exit(1)
	}

	if err := runner.Run(n, solve); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
