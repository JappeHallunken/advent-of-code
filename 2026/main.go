package main

import (
	"fmt"
	"os"
	"strconv"

	"advent-of-code-2026/day01"
	"advent-of-code-2026/day02"
	"advent-of-code-2026/day03"
	"advent-of-code-2026/day04"
)

var days = map[int]func(int) error{
	1: day01.Run,
	2: day02.Run,
	3: day03.Run,
	4: day04.Run,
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

	run, ok := days[n]
	if !ok {
		fmt.Fprintf(os.Stderr, "day %d not implemented\n", n)
		os.Exit(1)
	}

	if err := run(n); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
