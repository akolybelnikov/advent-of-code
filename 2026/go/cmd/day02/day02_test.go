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
		expected := 3415
		actual := part1(string(input))

		assertions.Equal(expected, actual)
	})

	t.Run("part 2", func(t *testing.T) {
		expected := 5467
		actual := part2(string(input))

		assertions.Equal(expected, actual)
	})
}

func Test_Part1(t *testing.T) {
	tests := []struct {
		name  string
		instr string
		want  int
	}{
		{
			name:  "program 1",
			instr: "roygbv",
			want:  11,
		},
		{
			name:  "program 2",
			instr: "vbgyor",
			want:  30,
		},
		{
			name:  "program 3",
			instr: "vvvvvv",
			want:  35,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := part1(tt.instr)
			assert.Equalf(t, tt.want, got, "in test %s", tt.name)
		})
	}
}

func Test_Part2(t *testing.T) {
	tests := []struct {
		name  string
		instr string
		want  int
	}{
		{
			name:  "program 1",
			instr: "rybryb",
			want:  32,
		},
		{
			name:  "program 2",
			instr: "vrvbvg",
			want:  33,
		},
		{
			name:  "program 3",
			instr: "groovyyoyo",
			want:  55,
		},
		{
			name:  "program 4",
			instr: "roygbvroygbvroygbv",
			want:  103,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := part2(tt.instr)
			assert.Equalf(t, tt.want, got, "in test %s", tt.name)
		})
	}
}

func Test_mapInstructions1(t *testing.T) {
	tests := []struct {
		name string
		inst string
		want []int
	}{
		{name: "red", inst: "r", want: []int{0}},
		{name: "orange", inst: "o", want: []int{1}},
		{name: "yellow", inst: "y", want: []int{2}},
		{name: "green", inst: "g", want: []int{3}},
		{name: "blue", inst: "b", want: []int{4}},
		{name: "violet", inst: "v", want: []int{5}},
		{name: "all recognized characters", inst: "roygbv", want: []int{0, 1, 2, 3, 4, 5}},
		{name: "preserves order and repetitions", inst: "vrryobg", want: []int{5, 0, 0, 2, 1, 4, 3}},
		{name: "ignores unknown characters", inst: "x!R", want: []int{}},
		{name: "ignores unknown characters between recognized characters", inst: "rx!g", want: []int{0, 3}},
		{name: "ignores unicode characters", inst: "r☃y", want: []int{0, 2}},
		{name: "empty input", inst: "", want: []int{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := mapInstructions1(tt.inst)
			assert.Equal(t, tt.want, got)
		})
	}
}

func Test_mapInstructions2(t *testing.T) {
	tests := []struct {
		name string
		inst string
		want map[int]int
	}{
		{
			name: "program 1",
			inst: "rybryb",
			want: map[int]int{0: 2, 2: 2, 4: 2},
		},
		{
			name: "program 2",
			inst: "vrvbvg",
			want: map[int]int{0: 1, 3: 1, 4: 1, 5: 3},
		},
		{
			name: "program 3",
			inst: "groovyyoyo",
			want: map[int]int{0: 1, 1: 4, 2: 3, 3: 1, 5: 1},
		},
		{
			name: "program 4",
			inst: "roygbvroygbvroygbv",
			want: map[int]int{0: 3, 1: 3, 2: 3, 3: 3, 4: 3, 5: 3},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := mapInstructions2(tt.inst)
			assert.Equal(t, tt.want, got)
		})
	}
}
