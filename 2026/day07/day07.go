// Package day07 implements the solution for Day 7 of Advent of Code 2026.
package day07

import (
	"fmt"
	"math"
	"strconv"
)

func atoi(s string) int {
	n, _ := strconv.Atoi(s)
	return n
}

func Solve(input string) error {
	shovel, err := part1(input)
	if err != nil {
		return err
	}

	fmt.Printf("Part 1 result: %d,%d\n", shovel.X, shovel.Y)

	x, err := part2(input)
	if err != nil {
		return err
	}

	fmt.Printf("Part 2 result: %d,%d\n", x.X, x.Y)
	return nil
}

func midpoint(a, b Coordinate) Coordinate {
	return Coordinate{
		X: (a.X + b.X) / 2,
		Y: (a.Y + b.Y) / 2,
	}
}

func part1(input string) (Coordinate, error) {
	return coordinateOf(input, "SHOVEL")
}

func part2(input string) (Coordinate, error) {
	return solveCoordinateSystem(input, "X")
}

func solveCoordinateSystem(input, target string) (Coordinate, error) {
	instructions := parseInstructions(input)
	relevantInstructions := instructionsForTarget(instructions, target)
	names := make(map[string]int)

	addName := func(name string) {
		if _, exists := names[name]; !exists {
			names[name] = len(names)
		}
	}

	for _, instruction := range relevantInstructions {
		addName(instruction.GetName())

		switch i := instruction.(type) {
		case OffsetInstruction:
			addName(i.From)
		case BetweenInstruction:
			addName(i.A)
			addName(i.B)
		}
	}

	targetIndex, ok := names[target]
	if !ok {
		return Coordinate{}, fmt.Errorf("target %s not found", target)
	}

	varCount := len(names) * 2
	equations := make([][]float64, 0, len(relevantInstructions)*2)

	for _, instruction := range relevantInstructions {
		switch i := instruction.(type) {
		case PositionInstruction:
			equations = append(equations,
				equation(varCount, map[int]float64{
					2 * names[i.Name]: 1,
				}, float64(i.Coordinate.X)),
				equation(varCount, map[int]float64{
					2*names[i.Name] + 1: 1,
				}, float64(i.Coordinate.Y)),
			)
		case OffsetInstruction:
			equations = append(equations,
				equation(varCount, map[int]float64{
					2 * names[i.Name]: 1,
					2 * names[i.From]: -1,
				}, float64(i.Offset.X)),
				equation(varCount, map[int]float64{
					2*names[i.Name] + 1: 1,
					2*names[i.From] + 1: -1,
				}, float64(i.Offset.Y)),
			)
		case BetweenInstruction:
			equations = append(equations,
				equation(varCount, map[int]float64{
					2 * names[i.Name]: 2,
					2 * names[i.A]:    -1,
					2 * names[i.B]:    -1,
				}, 0),
				equation(varCount, map[int]float64{
					2*names[i.Name] + 1: 2,
					2*names[i.A] + 1:    -1,
					2*names[i.B] + 1:    -1,
				}, 0),
			)
		}
	}

	solution, pivots, err := gaussianElimination(equations, varCount)
	if err != nil {
		return Coordinate{}, err
	}
	if !pivots[2*targetIndex] || !pivots[2*targetIndex+1] {
		return Coordinate{}, fmt.Errorf("coordinates of %s are underdetermined", target)
	}

	x, err := integerCoordinate(solution[2*targetIndex])
	if err != nil {
		return Coordinate{}, fmt.Errorf("X coordinate of %s: %w", target, err)
	}
	y, err := integerCoordinate(solution[2*targetIndex+1])
	if err != nil {
		return Coordinate{}, fmt.Errorf("Y coordinate of %s: %w", target, err)
	}

	return Coordinate{X: x, Y: y}, nil
}

func instructionsForTarget(instructions []Instruction, target string) []Instruction {
	connected := map[string]bool{target: true}

	for {
		changed := false

		for _, instruction := range instructions {
			names := instructionNames(instruction)
			instructionConnected := false
			for _, name := range names {
				if connected[name] {
					instructionConnected = true
					break
				}
			}
			if !instructionConnected {
				continue
			}

			for _, name := range names {
				if !connected[name] {
					connected[name] = true
					changed = true
				}
			}
		}

		if !changed {
			break
		}
	}

	relevant := make([]Instruction, 0)
	for _, instruction := range instructions {
		for _, name := range instructionNames(instruction) {
			if connected[name] {
				relevant = append(relevant, instruction)
				break
			}
		}
	}
	return relevant
}

func instructionNames(instruction Instruction) []string {
	names := []string{instruction.GetName()}

	switch i := instruction.(type) {
	case OffsetInstruction:
		names = append(names, i.From)
	case BetweenInstruction:
		names = append(names, i.A, i.B)
	}

	return names
}

func equation(variableCount int, coefficients map[int]float64, result float64) []float64 {
	row := make([]float64, variableCount+1)
	for index, coefficient := range coefficients {
		row[index] = coefficient
	}
	row[variableCount] = result
	return row
}

func gaussianElimination(equations [][]float64, variableCount int) ([]float64, []bool, error) {
	const epsilon = 1e-9
	pivotRow := 0
	pivotForColumn := make([]int, variableCount)
	for index := range pivotForColumn {
		pivotForColumn[index] = -1
	}

	for column := 0; column < variableCount && pivotRow < len(equations); column++ {
		bestRow := pivotRow
		for row := pivotRow + 1; row < len(equations); row++ {
			if math.Abs(equations[row][column]) > math.Abs(equations[bestRow][column]) {
				bestRow = row
			}
		}

		if math.Abs(equations[bestRow][column]) < epsilon {
			continue
		}

		equations[pivotRow], equations[bestRow] = equations[bestRow], equations[pivotRow]
		pivot := equations[pivotRow][column]
		for index := column; index <= variableCount; index++ {
			equations[pivotRow][index] /= pivot
		}

		for row := range equations {
			if row == pivotRow {
				continue
			}

			factor := equations[row][column]
			for index := column; index <= variableCount; index++ {
				equations[row][index] -= factor * equations[pivotRow][index]
			}
		}

		pivotForColumn[column] = pivotRow
		pivotRow++
	}

	for row := range equations {
		allZero := true
		for column := range variableCount {
			if math.Abs(equations[row][column]) >= epsilon {
				allZero = false
				break
			}
		}
		if allZero && math.Abs(equations[row][variableCount]) >= epsilon {
			return nil, nil, fmt.Errorf("inconsistent coordinate equations")
		}
	}

	solution := make([]float64, variableCount)
	pivots := make([]bool, variableCount)
	for column, row := range pivotForColumn {
		if row != -1 {
			solution[column] = equations[row][variableCount]
			pivots[column] = true
		}
	}

	return solution, pivots, nil
}

func integerCoordinate(value float64) (int, error) {
	rounded := math.Round(value)
	if math.Abs(value-rounded) > 1e-6 {
		return 0, fmt.Errorf("expected integer coordinate, got %f", value)
	}
	return int(rounded), nil
}

func coordinateOf(input, target string) (Coordinate, error) {
	instructions := parseInstructions(input)
	coordinates := make(map[string]Coordinate, len(instructions))
	remaining := make([]Instruction, 0, len(instructions))

	for _, instruction := range instructions {
		switch i := instruction.(type) {
		case PositionInstruction:
			coordinates[i.Name] = i.Coordinate
			if i.Name == target {
				return i.Coordinate, nil
			}
		default:
			remaining = append(remaining, instruction)
		}
	}

	for len(remaining) > 0 {
		progress := false
		next := make([]Instruction, 0, len(remaining))

		for _, instruction := range remaining {
			coordinate, ok := resolveInstruction(instruction, coordinates)
			if !ok {
				next = append(next, instruction)
				continue
			}

			coordinates[instruction.GetName()] = coordinate
			progress = true

			if instruction.GetName() == target {
				return coordinate, nil
			}
		}

		if !progress {
			return Coordinate{}, fmt.Errorf("could not resolve target %s", target)
		}

		remaining = next
	}

	return Coordinate{}, fmt.Errorf("target %s not found", target)
}

func resolveInstruction(
	instruction Instruction,
	coordinates map[string]Coordinate,
) (Coordinate, bool) {
	switch i := instruction.(type) {
	case PositionInstruction:
		return i.Coordinate, true
	case OffsetInstruction:
		fromCoord, ok := coordinates[i.From]
		if !ok {
			return Coordinate{}, false
		}
		return Coordinate{
			X: fromCoord.X + i.Offset.X,
			Y: fromCoord.Y + i.Offset.Y,
		}, true
	case BetweenInstruction:
		aCoord, okA := coordinates[i.A]
		bCoord, okB := coordinates[i.B]
		if !okA || !okB {
			return Coordinate{}, false
		}
		return midpoint(aCoord, bCoord), true
	default:
		panic("unknown instruction type")
	}
}
