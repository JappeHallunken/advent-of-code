package day03

import "testing"

var testCase1 = `#.###
.##.#
##.##
.#.#.
.##.#`

var testCase2 = `.##..
.##.#
.....
#.##.
..##.`

var testCase3 = `#.#.#
.....
#.#.#
.....
#.#.#`

var testCase4 = `#####
#####
#####
#####
#####`

var testCases = map[string]int{
		testCase1: 1,
		testCase2: 2,
		testCase3: 5,
		testCase4: 30,
	}

func TestPart1(t *testing.T) {		
	for input, expected := range testCases {
		t.Run(input, func(t *testing.T) {
			result, err := part1(input)
			if err != nil {
				t.Fatalf("part1 returned an error: %v", err)
			}
			if result != expected {
				t.Errorf("part1 = %d; want %d", result, expected)
			}
		})
	}
}
	

