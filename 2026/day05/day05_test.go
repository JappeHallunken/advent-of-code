package day05

import "testing"

const testString = "[9] [*9] [/2] [1->9] [oct] [bksp]"

func TestDay5(t *testing.T) {
	t.Run("Part 1", func(t *testing.T) {

		buttons, err := getButtons(testString)
		if err != nil {
			t.Fatal(err)
		}

		seqs, err := buttons.bruteForce()
		if err != nil {
			t.Fatal(err)
		}
		got := seqs.sumDistinctResults()

		want := 4268

		if got != want {
			t.Errorf("got %d, want %d", got, want)
		}
	})

	t.Run("Part 2", func(t *testing.T) {
		buttons, err := getButtons(testString)
		if err != nil {
			t.Fatal(err)
		}

		got, err := part2(buttons)
		if err != nil {
			t.Fatal(err)
		}

		want := 35332647
		if got != want {
			t.Errorf("got %d, want %d", got, want)
		}
	})
}
