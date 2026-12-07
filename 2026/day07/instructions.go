package day07

import "advent-of-code-2026/day06"

type Coordinate = day06.Coordinate

type PositionInstruction struct {
	Name       string
	Coordinate Coordinate
}

type OffsetInstruction struct {
	Name   string
	Offset Coordinate
	From   string
}

type BetweenInstruction struct {
	Name string
	A    string
	B    string
}

type Instruction interface {
	isInstruction()
	GetName() string
}

func (i PositionInstruction) GetName() string { return i.Name }
func (i OffsetInstruction) GetName() string   { return i.Name }
func (i BetweenInstruction) GetName() string  { return i.Name }

func (PositionInstruction) isInstruction() {}
func (OffsetInstruction) isInstruction()   {}
func (BetweenInstruction) isInstruction()  {}
