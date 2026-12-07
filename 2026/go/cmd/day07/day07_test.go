package main

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestSolution(t *testing.T) {
	assertions := assert.New(t)
	bytes, err := os.ReadFile("../../inputs/day07.txt")
	assert.NoError(t, err)

	input := string(bytes)

	t.Run("part 1", func(t *testing.T) {
		expected := 0
		actual := part1(input)

		assertions.Equal(actual, expected)
	})

	t.Run("part 2", func(t *testing.T) {
		expected := "17808,14704"
		actual := part2(input)

		assertions.Equal(actual, expected)
	})
}
