// Package day05 implements the solution for Day 5 of Advent of Code 2026.
package day05

import (
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

type buttonType int

const (
	buttonDigit buttonType = iota
	buttonMultiply
	buttonDivide
	buttonRange
	buttonOctave
	buttonBackspace
)

const limit = 3

type button struct {
	kind   buttonType
	value1 int
	value2 int
}

type buttons []button

type combinations map[int][]buttons

var (
	digitRegex    = regexp.MustCompile(`^\[[0-9]\]$`)
	multiplyRegex = regexp.MustCompile(`^\[\*[0-9]\]$`)
	divideRegex   = regexp.MustCompile(`^\[/[1-9]\]$`)
	rangeRegex    = regexp.MustCompile(`^\[[0-9]+->[0-9]+\]$`)
)

func Solve(input string) error {
	buttons, err := getButtons(input)
	if err != nil {
		return err
	}

	combs, err := buttons.bruteForce()
	if err != nil {
		return err
	}

	numbers := make([]int, 0, len(combs))
	for number := range combs {
		numbers = append(numbers, number)
	}
	sort.Ints(numbers)

	// for _, number := range numbers {
	// 	for _, sequence := range combs[number] {
	// 		fmt.Printf("%d: %s\n", number, formatButtons(sequence))
	// 	}
	// }
	resultPart1 := sumDistinctResults(combs)
	fmt.Println("Part 1 result:", resultPart1)

	return nil
}

func sumDistinctResults(combs combinations) int {
	sum := 0
	for number := range combs {
		sum += number
	}
	return sum
}

func getButtonType(input string) (buttonType, bool) {
	switch {
	case digitRegex.MatchString(input):
		return buttonDigit, true
	case multiplyRegex.MatchString(input):
		return buttonMultiply, true
	case divideRegex.MatchString(input):
		return buttonDivide, true
	case rangeRegex.MatchString(input):
		return buttonRange, true
	case input == "[oct]":
		return buttonOctave, true
	case input == "[bksp]":
		return buttonBackspace, true
	default:
		return 0, false
	}
}

func parseButton(input string) (button, error) {
	kind, ok := getButtonType(input)
	if !ok {
		return button{}, fmt.Errorf("invalid button input: %s", input)
	}

	btn := button{kind: kind}

	var err error

	switch kind {
	case buttonDigit:
		btn.value1, err = strconv.Atoi(input[1:2])

	case buttonMultiply, buttonDivide:
		btn.value1, err = strconv.Atoi(input[2:3])

	case buttonRange:
		values := strings.Split(input[1:len(input)-1], "->")

		btn.value1, err = strconv.Atoi(values[0])
		if err != nil {
			return button{}, err
		}

		btn.value2, err = strconv.Atoi(values[1])
	}

	if err != nil {
		return button{}, fmt.Errorf("parsing button %s: %w", input, err)
	}

	return btn, nil
}

func getButtons(input string) (buttons, error) {
	var bts buttons

	for rawButton := range strings.FieldsSeq(input) {
		btn, err := parseButton(rawButton)
		if err != nil {
			return nil, err
		}

		bts = append(bts, btn)
	}

	return bts, nil
}

// processSequence executes the sequence of button presses.
func (bts buttons) processSequence() (int, error) {
	result := 0

	for _, btn := range bts {
		switch btn.kind {
		case buttonDigit:
			if result == 0 {
				result = btn.value1
			} else {
				result = result*10 + btn.value1
			}

		case buttonMultiply:
			result *= btn.value1

		case buttonDivide:
			result /= btn.value1

		case buttonRange:
			strRes := strconv.Itoa(result)
			strRes = strings.ReplaceAll(
				strRes,
				strconv.Itoa(btn.value1),
				strconv.Itoa(btn.value2),
			)

			var err error
			result, err = strconv.Atoi(strRes)
			if err != nil {
				return 0, fmt.Errorf("processing range: %w", err)
			}

		case buttonOctave:
			octal := strconv.FormatInt(int64(result), 8)

			var err error
			result, err = strconv.Atoi(octal)
			if err != nil {
				return 0, fmt.Errorf("converting octal result: %w", err)
			}

		case buttonBackspace:
			strRes := strconv.Itoa(result)

			if len(strRes) <= 1 {
				result = 0
				continue
			}

			var err error
			result, err = strconv.Atoi(strRes[:len(strRes)-1])
			if err != nil {
				return 0, fmt.Errorf("processing backspace: %w", err)
			}
		}
	}

	return result, nil
}

func (bts buttons) bruteForce() (combinations, error) {
	result := combinations{0: {buttons{}}}

	var build func(buttons, int) error
	build = func(sequence buttons, targetLength int) error {
		if len(sequence) == targetLength {
			number, err := sequence.processSequence()
			if err != nil {
				return fmt.Errorf("processing combinations of length %d: %w", len(sequence), err)
			}

			if number != 0 {
				result[number] = append(result[number], append(buttons(nil), sequence...))
			}

			return nil
		}

		for _, btn := range bts {
			next := append(append(buttons(nil), sequence...), btn)
			if err := build(next, targetLength); err != nil {
				return err
			}
		}

		return nil
	}

	for length := 1; length <= limit; length++ {
		if err := build(nil, length); err != nil {
			return nil, err
		}
	}

	return result, nil
}

func formatButtons(bts buttons) string {
	if len(bts) == 0 {
		return "(no buttons pushed)"
	}

	var result strings.Builder

	for _, btn := range bts {
		switch btn.kind {
		case buttonDigit:
			fmt.Fprintf(&result, "[%d]", btn.value1)
		case buttonMultiply:
			fmt.Fprintf(&result, "[*%d]", btn.value1)
		case buttonDivide:
			fmt.Fprintf(&result, "[/%d]", btn.value1)
		case buttonRange:
			fmt.Fprintf(&result, "[%d->%d]", btn.value1, btn.value2)
		case buttonOctave:
			result.WriteString("[oct]")
		case buttonBackspace:
			result.WriteString("[bksp]")
		}
	}

	return result.String()
}
