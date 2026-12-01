package main

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestSolution(t *testing.T) {
	assertions := assert.New(t)
	input, err := os.ReadFile("../../inputs/day01.txt")
	if err != nil {
		t.Fatal(err)
	}

	t.Run("part 1", func(t *testing.T) {
		expected := 182499840
		actual := part1(string(input))
		assertions.Equal(expected, actual)
	})

	t.Run("part 2", func(t *testing.T) {
		expected := 0
		actual := part2(string(input))
		assertions.Equal(actual, expected)
	})
}
