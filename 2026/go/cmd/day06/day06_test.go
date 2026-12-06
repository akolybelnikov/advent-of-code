package main

import (
	"os"
	"testing"

	"github.com/akolybelnikov/advent-of-code/2026/go/internal/utils"
	"github.com/stretchr/testify/assert"
)

func TestSolution(t *testing.T) {
	assertions := assert.New(t)
	bytes, err := os.ReadFile("../../inputs/day06.txt")
	assert.NoError(t, err)

	input := string(bytes)

	t.Run("part 1", func(t *testing.T) {
		expected := 1327
		actual := part1(input)

		assertions.Equal(actual, expected)
	})

	t.Run("part 2", func(t *testing.T) {
		expected := "33,54"
		actual := part2(input)

		assertions.Equal(actual, expected)
	})
}

func Test_findCorners(t *testing.T) {
	realData, err := os.ReadFile("../../inputs/day06.txt")
	assert.NoError(t, err)
	realInput := string(realData)
	tests := []struct {
		name  string
		input string
		want  []string
	}{
		{
			name: "example input",
			input: `
			7-8
			6-9,8
			1-4,6
			5-7,6,2
			9-2,4
			3-1
			8-3
			`,
			want: []string{"4", "2", "3", "7"},
		},
		{
			name:  "real input",
			input: realInput,
			want:  []string{"863", "392", "703", "1301"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			lines, err := utils.ParseLines(tt.input)
			assert.NoError(t, err)
			matrix := makeAdjacencyMatrix(lines)
			assert.NotEmpty(t, matrix)
			got := findCorners(matrix)
			assert.Len(t, got, 4)
			for _, id := range got {
				assert.Contains(t, tt.want, id)
				// proof that every edge node has max 3 connections
				for aid := range matrix[id] {
					assert.Len(t, matrix[aid], 3)
				}
			}
		})
	}
}

func Test_dfs(t *testing.T) {
	exampleInput := `
			7-8
			6-9,8
			1-4,6
			5-7,6,2
			9-2,4
			3-1
			8-3
			`
	tests := []struct {
		name   string
		input  string
		start  string
		target string
		want   []string
	}{
		{
			name:   "4 -> 2",
			input:  exampleInput,
			start:  "4",
			target: "2",
			want:   []string{"4", "9", "2"},
		},
		{
			name:   "4 -> 3",
			input:  exampleInput,
			start:  "4",
			target: "3",
			want:   []string{"4", "1", "3"},
		},
		{
			name:   "3 -> 7",
			input:  exampleInput,
			start:  "3",
			target: "7",
			want:   []string{"3", "8", "7"},
		},
		{
			name:   "3 -> 4",
			input:  exampleInput,
			start:  "3",
			target: "4",
			want:   []string{"3", "1", "4"},
		},
		{
			name:   "2 -> 7",
			input:  exampleInput,
			start:  "2",
			target: "7",
			want:   []string{"2", "5", "7"},
		},
		{
			name:   "7 -> 3",
			input:  exampleInput,
			start:  "7",
			target: "3",
			want:   []string{"7", "8", "3"},
		},
		{
			name:   "7 -> 2",
			input:  exampleInput,
			start:  "7",
			target: "2",
			want:   []string{"7", "5", "2"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			lines, err := utils.ParseLines(tt.input)
			assert.NoError(t, err)
			matrix := makeAdjacencyMatrix(lines)
			assert.NotEmpty(t, matrix)
			got := dfs(tt.start, tt.target, matrix)
			assert.EqualValues(t, tt.want, got)
		})
	}
}

func Test_part1(t *testing.T) {
	exampleInput := `
			7-8
			6-9,8
			1-4,6
			5-7,6,2
			9-2,4
			3-1
			8-3
			`
	realData, err := os.ReadFile("../../inputs/day06.txt")
	assert.NoError(t, err)
	realInput := string(realData)
	tests := []struct {
		name  string
		input string
		want  int
	}{
		{
			name:  "example input",
			input: exampleInput,
			want:  6,
		},
		{
			name:  "real input",
			input: realInput,
			want:  1327,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := part1(tt.input)
			assert.Equalf(t, tt.want, got, "wanted %d, got %d", tt.want, got)
		})
	}
}

func Test_part2(t *testing.T) {
	exampleInput := `
			7-8
			6-9,8
			1-4,6
			5-7,6,2
			9-2,4
			3-1
			8-3
			`
	realData, err := os.ReadFile("../../inputs/day06.txt")
	assert.NoError(t, err)
	realInput := string(realData)
	tests := []struct {
		name  string
		input string
		want  int
	}{
		{
			name:  "example input",
			input: exampleInput,
			want:  0,
		},
		{
			name:  "real input",
			input: realInput,
			want:  0,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Run(tt.name, func(t *testing.T) {
				got := part2(tt.input)
				assert.Equalf(t, tt.want, got, "wanted %d, got %d", tt.want, got)
			})
		})
	}
}
