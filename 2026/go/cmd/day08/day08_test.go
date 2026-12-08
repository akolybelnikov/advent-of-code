package main

import (
	"fmt"
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestSolution(t *testing.T) {
	data, err := os.ReadFile("../../inputs/day08.txt")
	if err != nil {
		t.Fatal(err)
	}

	var inputSeed string
	var inputStart, passwordLength int
	if _, err := fmt.Sscanf(string(data), "Seed: %s\nPassword start: %d\nPassword length: %d", &inputSeed, &inputStart, &passwordLength); err != nil {
		t.Fatal(err)
	}

	t.Run("part 1", func(t *testing.T) {
		got := part1(inputSeed, inputStart, inputStart+passwordLength)
		assert.Equal(t, "mhsvkpmhfdvksdpm", got)
	})

	t.Run("part 2", func(t *testing.T) {
		got := part2(inputSeed, int64(inputStart)+100000000000000, passwordLength)
		assert.Equal(t, "vkpmshfdvkppdshf", got)
	})
}

func TestPart1(t *testing.T) {
	got := part1("abcde", 60, 68)
	assert.Equal(t, "dceacbed", got)
}

func TestPart2(t *testing.T) {
	got := part2("abcde", 100000000000060, 8)
	assert.Equal(t, "edebcaac", got)
}
