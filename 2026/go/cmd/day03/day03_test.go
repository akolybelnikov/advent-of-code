package main

import (
	"os"
	"testing"

	"github.com/akolybelnikov/advent-of-code/2026/go/internal/utils"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSolution(t *testing.T) {
	assertions := assert.New(t)
	bytes, err := os.ReadFile("../../inputs/day03.txt")
	if os.IsNotExist(err) {
		t.Skip("personal puzzle input is not available")
	}
	if err != nil {
		t.Fatal(err)
	}

	input := string(bytes)

	t.Run("part 1", func(t *testing.T) {
		expected := 352
		actual := part1(input)

		assertions.Equal(expected, actual)
	})

	t.Run("part 2", func(t *testing.T) {
		expected := 1794
		actual := part2(input)

		assertions.Equal(expected, actual)
	})
}

func Test_findSquaresForCoordinate(t *testing.T) {
	tests := []struct {
		name  string
		x     int
		y     int
		input string
		want  int
	}{
		{
			name: "1 square - 1",
			x:    0,
			y:    0,
			input: `
			#...#
			.....
			.....
			.....
			#...#
			`,
			want: 1,
		},
		{
			name: "1 square - 2",
			x:    1,
			y:    0,
			input: `
			.#..#
			.....
			.....
			.#..#
			.....
			`,
			want: 1,
		},
		{
			name: "1 square - 3",
			x:    1,
			y:    2,
			input: `
			.....
			.....
			.##..
			.##..
			.....
			`,
			want: 1,
		},
		{
			name: "1 square - 4",
			x:    1,
			y:    1,
			input: `
			#.###
			.##.#
			##.##
			.#.#.
			.##.#
			`,
			want: 1,
		},
	}
	for _, tt := range tests {
		lines, err := utils.ParseLines(tt.input)
		require.NoError(t, err)
		t.Run(tt.name, func(t *testing.T) {
			got := findSquaresForCoordinate(tt.x, tt.y, &lines)
			assert.Equalf(t, tt.want, got, "%s", tt.name)
		})
	}
}

func Test_part1(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  int
	}{
		{
			name: "2 squares - 1",
			input: `
			#..#
			.##.
			.##.
			#..#
			`,
			want: 2,
		},
		{
			name: "2 squares - 2",
			input: `
			#...#
			.....
			..#.#
			.....
			#.#.#
			`,
			want: 2,
		},
		{
			name: "2 squares - 3",
			input: `
			#...#..
			.......
			..#...#
			.......
			#...#..
			.......
			..#...#
			`,
			want: 2,
		},
		{
			name: "2 squares - 4",
			input: `
			.##..
			.##.#
			.....
			#.##.
			..##.
			`,
			want: 2,
		},
		{
			name: "5 squares",
			input: `
			#.#.#
			.....
			#.#.#
			.....
			#.#.#
			`,
			want: 5,
		},
		{
			name: "30 squares",
			input: `
			#####
			#####
			#####
			#####
			#####
			`,
			want: 30,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := part1(tt.input)
			assert.Equalf(t, tt.want, got, "%s", tt.name)
		})
	}
}

func Test_findTiltedSquaresForCoordinate(t *testing.T) {
	tests := []struct {
		name  string
		x     int
		y     int
		input string
		want  int
	}{
		{
			name: "1 square - 1",
			x:    0,
			y:    0,
			input: `
			#...#
			.....
			.....
			.....
			#...#
			`,
			want: 1,
		},
		{
			name: "1 square - 2",
			x:    0,
			y:    3,
			input: `
			.#...
			....#
			.....
			#....
			...#.
			`,
			want: 1,
		},
		{
			name: "1 square - 3",
			x:    0,
			y:    2,
			input: `
			..#..
			.....
			#...#
			.....
			..#..
			`,
			want: 1,
		},
		{
			name: "1 square - 4",
			x:    0,
			y:    2,
			input: `
			....#..
			.......
			#......
			.......
			......#
			.......
			..#....
			`,
			want: 1,
		},
	}
	for _, tt := range tests {
		lines, err := utils.ParseLines(tt.input)
		require.NoError(t, err)
		t.Run(tt.name, func(t *testing.T) {
			got := findTiltedSquaresForCoordinate(tt.x, tt.y, &lines)
			assert.Equalf(t, tt.want, got, "%s", tt.name)
		})
	}
}

func Test_part2(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  int
	}{
		{
			name: "6 squares - 1",
			input: `
			#..#..#
			.......
			.......
			#..#..#
			.......
			.......
			#..#..#
			`,
			want: 6,
		},
		{
			name: "6 squares - 2",
			input: `
			..#....
			....#..
			.#....#
			...#...
			#....#.
			..#....
			....#..
			`,
			want: 6,
		},
		{
			name: "5 squares",
			input: `
			#.###
			.##.#
			##.##
			.#.#.
			.##.#
			`,
			want: 5,
		},
		{
			name: "196 squares",
			input: `
			#######
			#######
			#######
			#######
			#######
			#######
			#######
			`,
			want: 196,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := part2(tt.input)
			assert.Equalf(t, tt.want, got, "%s", tt.name)
		})
	}
}
