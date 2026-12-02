// Package helpers contains functions to read in files and return the types needed for solving the puzzles
package helpers

import (
	"bufio"
	"os"
	"strings"
)

func ReadStringToSlice(s string) []string {
	return strings.Fields(s)
}

func ReadFileToString(path string) (string, error) {
	readFile, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer readFile.Close()

	fileScanner := bufio.NewScanner(readFile)

	var result strings.Builder

	for fileScanner.Scan() {
		result.WriteString(fileScanner.Text())
		result.WriteByte('\n')
	}

	if err := fileScanner.Err(); err != nil {
		return "", err
	}

	return result.String(), nil
}
