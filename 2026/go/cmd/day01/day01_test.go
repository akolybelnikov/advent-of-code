package main

import (
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestSolution(t *testing.T) {
	input, err := os.ReadFile("../../inputs/day01.txt")
	if os.IsNotExist(err) {
		t.Skip("personal puzzle input is not available")
	}
	if err != nil {
		t.Fatal(err)
	}

	t.Run("part 1", func(t *testing.T) {
		assert.Equal(t, 182499840, part1(string(input)))
	})

	t.Run("part 2", func(t *testing.T) {
		t.Skip("personal Part Two answer has not been recorded")
	})
}

func TestSortingDirections(t *testing.T) {
	input := strings.Repeat("2\n", 6) +
		strings.Repeat("3\n", 5) +
		strings.Repeat("5\n", 4) +
		strings.Repeat("7\n", 3) +
		strings.Repeat("11\n", 2) +
		"13\n"

	t.Run("part 1", func(t *testing.T) {
		assert.Equal(t, 30, part1(input))
	})

	t.Run("part 2", func(t *testing.T) {
		assert.Equal(t, 1001, part2(input))
	})
}
