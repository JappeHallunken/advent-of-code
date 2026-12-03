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

var testCases21 = `....#..
.......
#......
.......
......#
.......
..#....`

var testCases22 = `..#....
....#..
.#....#
...#...
#....#.
..#....
....#..`

var testCases23 = `#.###
.##.#
##.##
.#.#.
.##.#`

var testCases24 = `#######
#######
#######
#######
#######
#######
#######`

func TestForest(t *testing.T) {
	tests := []struct {
		name  string
		input string
		part  int
		want  int
	}{
		{"Part 1 – Example 1", testCase1, 1, 1},
		{"Part 1 – Example 2", testCase2, 1, 2},
		{"Part 1 – Example 3", testCase3, 1, 5},
		{"Part 1 – Example 4", testCase4, 1, 30},

		{"Part 2 – Example 1", testCases21, 2, 1},
		{"Part 2 – Example 2", testCases22, 2, 6},
		{"Part 2 – Example 3", testCases23, 2, 5},
		{"Part 2 – Example 4", testCases24, 2, 196},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			forest, err := mapForest(tt.input)
			if err != nil {
				t.Fatal(err)
			}

			var got int
			switch tt.part {
			case 1:
				got = forest.countSquares()
			case 2:
				got = forest.part2()
			}

			if got != tt.want {
				t.Errorf("got %d, want %d", got, tt.want)
			}
		})
	}
}
