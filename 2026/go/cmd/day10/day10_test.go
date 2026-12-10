package main

import (
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

var exampleRegions = []string{
	`###################
#@#...#@....#@....#
#.#.#.#.###.#.#####
#...#.#.#.#.#.#...#
#.#####.#.#.#.#.#.#
#....S#...#S#...#S#
###################`,
	`#########################
#@..#.#@....#@..#.#@....#
#.###.#.#####.#.#.#####.#
#.....#.#...#.#.#.#.#...#
#####.#.#.###.###.#.#.###
#....S#....S#....S#....S#
#########################`,
	`#########################
#@..#...#@....#.#@......#
#.#.#.#.#.#####.#.#.#####
#.#...#.#.#.....#.#.....#
#.#######.#.###.#.#####.#
#...#...#.#...#.#.#...#.#
#.#.#.###.###.#.#.###.#.#
#.#....S#.....#S#...#..S#
#########################`,
}

func TestExamples(t *testing.T) {
	for i, expected := range []int{28, 36, 48} {
		assert.Equal(t, expected, minInstructions(strings.Split(exampleRegions[i], "\n")))
	}
	for i, expected := range []int{21, 16, 34} {
		assert.Equal(t, expected, minBroadcasts(strings.Split(exampleRegions[i], "\n")))
	}
	input := strings.Join(exampleRegions, "\n\n")
	assert.Equal(t, int64(48384), part1(input))
	assert.Equal(t, int64(48384), part1(strings.ReplaceAll(input, "\n", "\r\n")+"\r\n"))
	assert.Equal(t, int64(11424), part2(input))
	assert.Equal(t, int64(11424), part2(strings.ReplaceAll(input, "\n", "\r\n")+"\r\n"))
}

func TestBroadcasts(t *testing.T) {
	tests := []struct {
		name, input string
		want        int64
	}{
		{"empty", "\n", 0},
		{"single robot", "@..S", 3},
		{"blocked robots wait", "@S#@..S", 3},
		{"shelters are not absorbing", "@S.#@.S..", 4},
		{"followers move simultaneously", "@@SS", 2},
		{"blocking propagates", "@@@SSS", 3},
		{"multiply regions", "@S\n\n@..S", 3},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, part2(tt.input))
		})
	}
	t.Run("no solution", func(t *testing.T) {
		assert.Panics(t, func() { part2("@#S") })
		assert.Panics(t, func() { part2("@S#S@") })
	})
}

func TestAssignments(t *testing.T) {
	tests := []struct {
		name, input string
		want        int64
	}{
		{"empty", "\n", 0},
		{"single robot", "@..S", 3},
		{"detour around crystals", "@#S\n...", 4},
		{"robots share a corridor", "@@SS", 4},
		// Greedily giving the first robot its nearest shelter costs 7;
		// giving it the upper shelter instead lets the second finish in 1.
		{"competing shelters", "S....\n.....\n..@S@", 5},
		{"unreachable cross assignments", "@S#S@", 2},
		{"choose among extra shelters", "S@..S", 1},
		{"multiply regions", "@..S\n\n@S", 3},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, part1(tt.input))
		})
	}
	t.Run("no complete assignment", func(t *testing.T) {
		assert.Panics(t, func() { part1("@@S") })
		assert.Panics(t, func() { part1("@#S") })
	})
}

func TestSolution(t *testing.T) {
	data, err := os.ReadFile("../../inputs/day10.txt")
	if err != nil {
		t.Fatal(err)
	}
	// Local regression value; not yet verified by submission.
	assert.Equal(t, int64(46953553920), part1(string(data)))
	assert.Equal(t, int64(1083440000), part2(string(data)))
}
