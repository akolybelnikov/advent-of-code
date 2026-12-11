package main

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestSolution(t *testing.T) {
	assertions := assert.New(t)
	data, err := os.ReadFile("../../inputs/day11.txt")
	if err != nil {
		t.Fatal(err)
	}
	input := string(data)

	t.Run("part 1", func(t *testing.T) {
		expected := int64(146879098)
		actual := part1(input)

		assertions.Equal(expected, actual)
	})

	t.Run("part 2", func(t *testing.T) {
		expected := int64(142334843696220)
		actual := part2(input)

		assertions.Equal(expected, actual)
	})
}

func Test_part1(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  int64
	}{
		{
			name: "example input",
			input: `
				acc = acc + 48 if acc < 460
				acc = 1538 - acc
				acc = 2109 - acc if acc > 1055
				acc = acc + 513
				acc = acc + -8 if acc > 1554
				acc = 3937 - acc
				acc = 4773 - acc if acc > 2385
				acc = acc + 1 if acc > 2380
				acc = 4765 - acc if acc < 2382
				acc = acc + -1 if acc < 2384
				acc = 4769 - acc if acc < 2385
				acc = acc + -359
			`,
			want: 3545,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := part1(tt.input)
			assert.Equalf(t, tt.want, got, "wanted %d, but got %d", tt.want, got)
		})
	}
}

func Test_part2(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  int64
	}{
		{
			name: "example input",
			input: `
				acc = acc + 48 if acc < 460
				acc = 1538 - acc
				acc = 2109 - acc if acc > 1055
				acc = acc + 513
				acc = acc + -8 if acc > 1554
				acc = 3937 - acc
				acc = 4773 - acc if acc > 2385
				acc = acc + 1 if acc > 2380
				acc = 4765 - acc if acc < 2382
				acc = acc + -1 if acc < 2384
				acc = 4769 - acc if acc < 2385
				acc = acc + -359
			`,
			want: 40,
		},
		{
			name:  "negative starting value",
			input: "acc = -2026 - acc",
			want:  1,
		},
		{
			name:  "starting value above brute-force limit",
			input: "acc = 200000 - acc",
			want:  1,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := part2(tt.input)
			assert.Equalf(t, tt.want, got, "wanted %d, but got %d\n", tt.want, got)
		})
	}
}
