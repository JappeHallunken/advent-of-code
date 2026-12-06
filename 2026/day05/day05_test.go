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
		got := sumDistinctResults(seqs)

		want := 4268

		if got != want {
			t.Errorf("got %d, want %d", got, want)
		}
	})
}
