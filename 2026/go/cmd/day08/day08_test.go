package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestSolution(t *testing.T) {
	assertions := assert.New(t)
	t.Run("part 1", func(t *testing.T) {
		expected := "mhsvkpmhfdvksdpm"
		actual := part1(seed, start, end)

		assertions.Equal(expected, actual)
	})

	t.Run("part 2", func(t *testing.T) {
		expected := 0
		actual := part2()

		assertions.Equal(actual, expected)
	})
}

func Test_part1(t *testing.T) {
	tests := []struct {
		name  string
		seed  string
		start int
		end   int
		want  string
	}{
		{
			name:  "example input part 1",
			seed:  "abcde",
			start: 60,
			end:   68,
			want:  "dceacbed",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := part1(tt.seed, tt.start, tt.end)
			assert.Equalf(t, tt.want, got, "wanted %, but got %", tt.want, got)
		})
	}
}
