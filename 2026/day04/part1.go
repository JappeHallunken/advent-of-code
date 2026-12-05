package day04

import "strings"

func (bc Barcode) findMinimumInstructions() int {
	for range []rune(bc) {
		for length := 1; length <= len(bc); length++ {
			if bc.isValidLength(length) {
				return length
			}
		}
	}
	return 0
}

func (bc Barcode) isValidLength(length int) bool {
	lenBarcode := len(bc)

	if lenBarcode < length {
		return false
	}
	instructions := make([]rune, lenBarcode)

	for i, char := range []rune(bc) {
		if char == '?' {
			continue
		}

		index := i % length

		if instructions[index] == 0 {
			instructions[index] = char
			continue
		}

		if instructions[index] != char {
			return false
		}
	}
	return true
}

func (bc Barcode) isValidColors() bool {
	for _, char := range bc {
		if !strings.ContainsRune(allowedColors, char) && char != '?' {
			return false
		}
	}
	return true
}
