package main

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestSolution(t *testing.T) {
	assertions := assert.New(t)
	bytes, err := os.ReadFile("../../inputs/day04.txt")
	if os.IsNotExist(err) {
		t.Skip("personal puzzle input is not available")
	}
	if err != nil {
		t.Fatal(err)
	}

	input := string(bytes)

	t.Run("part 1", func(t *testing.T) {
		expected := 8157
		actual := part1(input)

		assertions.Equal(expected, actual)
	})

	t.Run("part 2", func(t *testing.T) {
		expected := 1675
		actual := part2(input)

		assertions.Equal(expected, actual)
	})
}

func Test_findShortestInstruction(t *testing.T) {
	tests := []struct {
		name string
		line string
		want int
	}{
		{
			name: "rgbrgbrgbr - 3",
			line: "rgbrgbrgbr",
			want: 3,
		},
		{
			name: "?rv - 2",
			line: "?rv",
			want: 2,
		},

		{
			name: "o??v???y - 5",
			line: "o??v???y",
			want: 5,
		},
		{
			name: "??bg?v?? - 4",
			line: "??bg?v??",
			want: 4,
		},

		{
			name: "??b????? - 1",
			line: "??b?????",
			want: 1,
		},
		{
			name: "??? - 1",
			line: "???",
			want: 1,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := findShortestInstruction(tt.line)
			if got != tt.want {
				t.Errorf("findShortestInstruction() = %v, want %v", got, tt.want)
			}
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
			name: "sum == 16",
			input: `
			rgbrgbrgbr
			?rv
			o??v???y
			??bg?v??
			??b?????
			???
			`,
			want: 16,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := part1(tt.input)
			if got != tt.want {
				t.Errorf("part1() = %v, want %v", got, tt.want)
			}
		})
	}
}
