package day07

import (
	"regexp"
	"strings"
)

var (
	atPattern      = regexp.MustCompile(`^(\w+) is at (-?\d+),(-?\d+)$`)
	offsetPattern  = regexp.MustCompile(`^(\w+) is ([+-]\d+),([+-]\d+) from (\w+)$`)
	betweenPattern = regexp.MustCompile(`^(\w+) is between (\w+) and (\w+)$`)
)

type Instructions []Instruction

func parseInstructions(input string) Instructions {
	lines := strings.Split(strings.TrimSpace(input), "\n")
	instructions := make(Instructions, 0, len(lines))

	for _, line := range lines {
		switch {
		case atPattern.MatchString(line):
			matches := atPattern.FindStringSubmatch(line)
			name := matches[1]
			x := matches[2]
			y := matches[3]
			instructions = append(instructions, PositionInstruction{
				Name: name,
				Coordinate: Coordinate{
					X: Atoi(x),
					Y: Atoi(y),
				},
			})
		case offsetPattern.MatchString(line):
			matches := offsetPattern.FindStringSubmatch(line)
			name := matches[1]
			x := matches[2]
			y := matches[3]
			from := matches[4]
			instructions = append(instructions, OffsetInstruction{
				Name: name,
				Offset: Coordinate{
					X: Atoi(x),
					Y: Atoi(y),
				},
				From: from,
			})
		case betweenPattern.MatchString(line):
			matches := betweenPattern.FindStringSubmatch(line)
			name := matches[1]
			a := matches[2]
			b := matches[3]
			instructions = append(instructions, BetweenInstruction{
				Name: name,
				A:    a,
				B:    b,
			})
		default:
			panic("invalid instruction: " + line)
		}
	}

	return instructions
}
