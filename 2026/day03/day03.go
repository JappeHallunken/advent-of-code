// Package day03 implements the solution for Day 3 of Advent of Code 2026.
package day03

import (
	"advent-of-code-2026/helpers"
	"fmt"
	"strings"
)

type Forest [][]bool

func Run(day int) error {
	path := fmt.Sprintf("./day%02d/input", day)
	input, err := helpers.ReadFileToString(path)

	if err != nil {
		return err
	}

	forest, err := mapForest(input)
	if err != nil {
		return err
	}

	result1 := forest.countSquares()
	fmt.Println("Part 1 result:", result1)

	result2 := forest.part2()
	fmt.Println("Part 2 result:", result2)
	return nil
}

func (f Forest) forEachTree(fn func(x, y int)) {
	for y := range f {
		for x := range f[y] {
			if f[y][x] {
				fn(x, y)
			}
		}
	}
}

func mapForest(input string) (Forest, error) {
	lines := strings.Split(strings.TrimSpace(input), "\n")

	height := len(lines)
	width := len(lines[0])

	forest := make(Forest, height)

	for i := range forest {
		forest[i] = make([]bool, width)
	}

	x, y := 0, 0
	for _, r := range input {
		if r != '#' && r != '.' && r != '\n' {
			return nil, fmt.Errorf("invalid character in input: %c", r)
		}
		if r == '\n' {
			y++
			x = 0
			continue
		}

		forest[y][x] = r == '#'
		x++
	}
	return forest, nil
}

func (f Forest) countSquares() int {
	count := 0

	height := len(f)
	if height == 0 {
		return 0
	}

	width := len(f[0])
	if width == 0 {
		panic("width is 0")
	}

	f.forEachTree(func(x, y int) {
		maxDist := min(height-y-1, width-x-1)

		for d := 1; d <= maxDist; d++ {
			if f[y][x+d] &&
				f[y+d][x] &&
				f[y+d][x+d] {
				count++
			}
		}
	})

	return count
}

type Point struct {
	X, Y int
}

type Vector struct {
	X, Y int
}

func (v Vector) Rotate90() Vector {
	return Vector{
		X: -v.Y,
		Y: v.X,
	}
}

func (f Forest) part2() int {
	count := 0
	seen := make(map[[4]Point]bool)

	f.forEachTree(func(x, y int) {
		a := Point{X: x, Y: y}

		f.forEachTree(func(x2, y2 int) {
			b := Point{X: x2, Y: y2}

			// Gleicher Punkt überspringen
			if a == b {
				return
			}

			// Verbindungsvektor berechnen
			v := Vector{
				X: b.X - a.X,
				Y: b.Y - a.Y,
			}

			// Vektor drehen
			rotated := v.Rotate90()

			// Weitere Eckpunkte berechnen
			c := Point{
				X: b.X + rotated.X,
				Y: b.Y + rotated.Y,
			}

			d := Point{
				X: a.X + rotated.X,
				Y: a.Y + rotated.Y,
			}

			// TODO: Grenzen prüfen
			if c.X < 0 || c.X >= len(f[0]) || c.Y < 0 || c.Y >= len(f) ||
				d.X < 0 || d.X >= len(f[0]) || d.Y < 0 || d.Y >= len(f) {
				return
			}

			if f[c.Y][c.X] && f[d.Y][d.X] {
				square := [4]Point{a, b, c, d}
				sorted := sortPoints(square)
				if !seen[sorted] {
					seen[sorted] = true
					count++
				}
			}
		})
	})

	return count
}

func sortPoints(points [4]Point) [4]Point {
	sorted := points
	for i := range sorted {
		for j := 0; j < len(sorted)-i-1; j++ {
			if sorted[j].X > sorted[j+1].X || (sorted[j].X == sorted[j+1].X && sorted[j].Y > sorted[j+1].Y) {
				sorted[j], sorted[j+1] = sorted[j+1], sorted[j]
			}
		}
	}
	return sorted
}
