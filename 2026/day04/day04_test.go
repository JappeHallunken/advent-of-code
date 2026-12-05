package day04

import "testing"

var testInput1 = `rgbrgbrgbr
?rv
o??v???y
??bg?v??
??b?????
???`

var testInput2 = `rro??
?g
?g???
??r?????
??g?
??
yy?v?o
???v
b?g??
?y??v?or
????r?o
??
?????
?r??v?r`

const wantPart1Result1 = 16
const wantPart1Result2 = 16

func TestPart1(t *testing.T) {
	t.Run("Test Part 1", func(t *testing.T) {
		got, err := part1(testInput1)
		if err != nil {
			t.Fatal(err)
		}
		want := wantPart1Result1

		if got != want {
			t.Errorf("got %d, want %d", got, want)
		}

	})
}

func TestPart2(t *testing.T) {
	t.Run("Test Part 2", func(t *testing.T) {
		got, err := part2(testInput2)
		if err != nil {
			t.Fatal(err)
		}

		if got != wantPart1Result2 {
			t.Errorf("got %d, want %d", got, wantPart1Result2)
		}
	})
}
