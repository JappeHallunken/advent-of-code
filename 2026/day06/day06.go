// Package day06 implements the solution for Day 6 of Advent of Code 2026.
package day06

import (
	"fmt"
	"strconv"
	"strings"
)

type Node int

type Graph map[Node][]Node

type Coordinate struct {
	X int
	Y int
}

var coordinates = map[Node]Coordinate{
	1: {X: 47, Y: 30},
	2: {X: 29, Y: 59},
	3: {X: 56, Y: 35},
}

const target = Node(2026)

func Solve(input string) error {
	part1Result, err := part1(input)
	if err != nil {
		return err
	}

	fmt.Println("Part 1 result:", part1Result)

	part2Result, err := part2(input, coordinates, target)
	if err != nil {
		return err
	}

	fmt.Printf("Part 2 result: %d,%d\n", part2Result.X, part2Result.Y)
	return nil
}

func part1(input string) (int, error) {
	graph, err := parseInput(input)
	if err != nil {
		return -1, err
	}
	// fmt.Println("Graph:", graph)

	center := graph.center()
	// fmt.Println("Center node:", center)
	return int(center), nil
}

func part2(input string, anchors map[Node]Coordinate, target Node) (Coordinate, error) {
	graph, err := parseInput(input)
	if err != nil {
		return Coordinate{}, err
	}

	from1 := graph.bfs(1)
	from2 := graph.bfs(2)
	from3 := graph.bfs(3)

	d1, ok1 := from1[target]
	d2, ok2 := from2[target]
	d3, ok3 := from3[target]

	if !ok1 || !ok2 || !ok3 {
		return Coordinate{}, fmt.Errorf("node 2026 is not reachable from all anchors")
	}

	return findCoordinate(graph, target, d1, d2, d3, anchors)
}

func parseLine(line string) (Node, []Node, error) {
	left, right, found := strings.Cut(line, "-")
	if !found {
		return -1, nil, fmt.Errorf("invalid input: %s", line)
	}
	neighbors := strings.Split(right, ",")

	node, err := strconv.Atoi(left)
	if err != nil {
		return -1, nil, err
	}

	var connected []Node

	for _, neighbor := range neighbors {
		n, err := strconv.Atoi(neighbor)
		if err != nil {
			return -1, nil, err
		}

		connected = append(connected, Node(n))
	}
	return Node(node), connected, nil
}

func parseInput(input string) (Graph, error) {
	graph := make(Graph)

	lines := strings.SplitSeq(strings.TrimSpace(input), "\n")

	for line := range lines {
		node, connected, err := parseLine(line)
		if err != nil {
			return nil, err
		}

		for _, neighbor := range connected {
			graph[node] = append(graph[node], neighbor)
			graph[neighbor] = append(graph[neighbor], node)
		}
	}

	return graph, nil
}

func (g Graph) bfs(start Node) map[Node]int {
	distances := map[Node]int{start: 0}
	queue := []Node{start}

	for len(queue) > 0 {
		current := queue[0]
		queue = queue[1:]

		for _, neighbor := range g[current] {
			if _, visited := distances[neighbor]; visited {
				continue
			}

			distances[neighbor] = distances[current] + 1
			queue = append(queue, neighbor)
		}
	}

	return distances
}

func eccentricity(distances map[Node]int) int {
	maxDistance := 0

	for _, distance := range distances {
		if distance > maxDistance {
			maxDistance = distance
		}
	}

	return maxDistance
}

func (g Graph) center() Node {
	minEccentricity := -1
	var center Node

	for node := range g {
		distances := g.bfs(node)
		ecc := eccentricity(distances)

		if minEccentricity == -1 || ecc < minEccentricity {
			minEccentricity = ecc
			center = node
		}
	}

	return center
}

func abs(n int) int {
	if n < 0 {
		return -n
	}
	return n
}

func manhattan(a, b Coordinate) int {
	return abs(a.X-b.X) + abs(a.Y-b.Y)
}

func findCoordinate(
	graph Graph,
	target Node,
	d1, d2, d3 int,
	anchors map[Node]Coordinate,
) (Coordinate, error) {
	distances := []map[Node]int{
		graph.bfs(1),
		graph.bfs(2),
		graph.bfs(3),
	}
	candidates := make(map[Node]map[Coordinate]bool, len(graph))

	for node := range graph {
		candidates[node] = coordinateCandidates(
			distances[0][node],
			distances[1][node],
			distances[2][node],
			anchors,
		)
	}

	changed := true
	for changed {
		changed = false
		for node, neighbors := range graph {
			for _, neighbor := range neighbors {
				for candidate := range candidates[node] {
					if hasAdjacentCoordinate(candidate, candidates[neighbor]) {
						continue
					}

					delete(candidates[node], candidate)
					changed = true
				}
			}
		}
	}

	if len(candidates[target]) != 1 {
		return Coordinate{}, fmt.Errorf(
			"expected exactly one coordinate, found %d",
			len(candidates[target]),
		)
	}

	for candidate := range candidates[target] {
		return candidate, nil
	}

	return Coordinate{}, fmt.Errorf("no coordinate found")
}

func coordinateCandidates(d1, d2, d3 int, anchors map[Node]Coordinate) map[Coordinate]bool {
	a1 := anchors[1]
	a2 := anchors[2]
	a3 := anchors[3]
	candidates := make(map[Coordinate]bool)

	for dx := -d1; dx <= d1; dx++ {
		dy := d1 - abs(dx)

		for _, offsetY := range []int{dy, -dy} {
			candidate := Coordinate{
				X: a1.X + dx,
				Y: a1.Y + offsetY,
			}

			if manhattan(candidate, a2) == d2 &&
				manhattan(candidate, a3) == d3 {
				candidates[candidate] = true
			}
		}
	}

	return candidates
}

func hasAdjacentCoordinate(candidate Coordinate, neighbors map[Coordinate]bool) bool {
	for neighbor := range neighbors {
		if manhattan(candidate, neighbor) == 1 {
			return true
		}
	}

	return false
}
