package main

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestSolution(t *testing.T) {
	assertions := assert.New(t)
	input, err := os.ReadFile("../../inputs/day02.txt")
	if os.IsNotExist(err) {
		t.Skip("personal puzzle input is not available")
	}
	if err != nil {
		t.Fatal(err)
	}

	t.Run("part 1", func(t *testing.T) {
		expected := 0
		actual := part1(string(input))

		assertions.Equal(actual, expected)
	})

	t.Run("part 2", func(t *testing.T) {
		expected := 0
		actual := part2(string(input))

		assertions.Equal(actual, expected)
	})
}

func Test_mapInstruction(t *testing.T) {
	tests := []struct {
		name string
		inst string
		want []uint8
	}{
		{name: "red", inst: "r", want: []uint8{0}},
		{name: "orange", inst: "o", want: []uint8{1}},
		{name: "yellow", inst: "y", want: []uint8{2}},
		{name: "green", inst: "g", want: []uint8{3}},
		{name: "blue", inst: "b", want: []uint8{4}},
		{name: "violet", inst: "v", want: []uint8{5}},
		{name: "all recognized characters", inst: "roygbv", want: []uint8{0, 1, 2, 3, 4, 5}},
		{name: "preserves order and repetitions", inst: "vrryobg", want: []uint8{5, 0, 0, 2, 1, 4, 3}},
		{name: "ignores unknown characters", inst: "x!R", want: []uint8{}},
		{name: "ignores unknown characters between recognized characters", inst: "rx!g", want: []uint8{0, 3}},
		{name: "ignores unicode characters", inst: "r☃y", want: []uint8{0, 2}},
		{name: "empty input", inst: "", want: []uint8{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := mapInstruction(tt.inst)
			assert.Equal(t, tt.want, got)
		})
	}
}
