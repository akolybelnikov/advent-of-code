package main

import (
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestSolution(t *testing.T) {
	assertions := assert.New(t)
	bytes, err := os.ReadFile("../../inputs/day05.txt")
	if os.IsNotExist(err) {
		t.Skip("personal puzzle input is not available")
	}
	if err != nil {
		t.Fatal(err)
	}

	input := string(bytes)
	input = strings.Trim(input, " \n\t\r ")

	t.Run("part 1", func(t *testing.T) {
		expected := 23444
		actual := part1(input)

		assertions.Equal(actual, expected)
	})

	t.Run("part 2", func(t *testing.T) {
		expected := 40914088
		actual := part2(input)

		assertions.Equal(actual, expected)
	})
}

func Test_parseButtons(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    []button
		wantErr bool
	}{
		{
			name:    "example input",
			input:   "[9] [*9] [/2] [1->9] [oct] [bksp]",
			wantErr: false,
			want: []button{
				{op: set, new: 9},
				{op: mul, factor: 9},
				{op: div, factor: 2},
				{op: repl, old: 1, new: 9},
				{op: oct},
				{op: bksp},
			},
		},
		{
			name:    "real input",
			input:   "[/3] [7] [*9] [0->1] [9] [*6] [bksp] [1->9] [oct]",
			wantErr: false,
			want: []button{
				{op: div, factor: 3},
				{op: set, new: 7},
				{op: mul, factor: 9},
				{op: repl, old: 0, new: 1},
				{op: set, new: 9},
				{op: mul, factor: 6},
				{op: bksp},
				{op: repl, old: 1, new: 9},
				{op: oct},
			},
		},
		{
			name:    "invalid replacement",
			input:   "[1->x]",
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, gotErr := parseButtons(tt.input)
			if gotErr != nil {
				if !tt.wantErr {
					t.Errorf("parseButtons() failed: %v", gotErr)
				}
				return
			}
			if tt.wantErr {
				t.Fatal("parseButtons() succeeded unexpectedly")
			}
			assert.Equal(t, tt.want, got)
		})
	}
}

func Test_getButtonCombinations(t *testing.T) {
	tests := []struct {
		name             string
		buttons          []button
		wantCount        int
		wantInstructions []instruction
	}{
		{
			name: "example input",
			buttons: []button{
				{op: set, new: 9},
				{op: mul, factor: 9},
				{op: div, factor: 2},
				{op: repl, old: 1, new: 9},
				{op: oct},
				{op: bksp},
			},
			wantCount: 258,
			wantInstructions: []instruction{
				{{op: set, new: 9}, {op: oct}, {op: bksp}},
				{{op: set, new: 9}, {op: div, factor: 2}, {op: div, factor: 2}},
				{{op: set, new: 9}, {op: div, factor: 2}},
				{{op: set, new: 9}, {op: oct}, {op: div, factor: 2}},
				{{op: set, new: 9}, {op: mul, factor: 9}, {op: bksp}},
				{{op: set, new: 9}},
				{{op: set, new: 9}, {op: oct}},
				{{op: set, new: 9}, {op: oct}, {op: oct}},
				{{op: set, new: 9}, {op: div, factor: 2}, {op: mul, factor: 9}},
				{{op: set, new: 9}, {op: mul, factor: 9}, {op: div, factor: 2}},
				{{op: set, new: 9}, {op: set, new: 9}, {op: div, factor: 2}},
				{{op: set, new: 9}, {op: mul, factor: 9}},
				{{op: set, new: 9}, {op: mul, factor: 9}, {op: repl, old: 1, new: 9}},
				{{op: set, new: 9}, {op: set, new: 9}},
				{{op: set, new: 9}, {op: oct}, {op: set, new: 9}},
				{{op: set, new: 9}, {op: mul, factor: 9}, {op: oct}},
				{{op: set, new: 9}, {op: set, new: 9}, {op: oct}},
				{{op: set, new: 9}, {op: mul, factor: 9}, {op: mul, factor: 9}},
				{{op: set, new: 9}, {op: mul, factor: 9}, {op: set, new: 9}},
				{{op: set, new: 9}, {op: set, new: 9}, {op: mul, factor: 9}},
				{{op: set, new: 9}, {op: set, new: 9}, {op: set, new: 9}},
			},
		},
		{
			name: "real input",
			buttons: []button{
				{op: div, factor: 3},
				{op: set, new: 7},
				{op: mul, factor: 9},
				{op: repl, old: 0, new: 1},
				{op: set, new: 9},
				{op: mul, factor: 6},
				{op: bksp},
				{op: repl, old: 1, new: 9},
				{op: oct},
			},
			wantCount: 819,
			wantInstructions: []instruction{
				{{op: set, new: 7}},
				{{op: set, new: 7}, {op: oct}, {op: set, new: 9}},
				{{op: set, new: 9}, {op: set, new: 7}, {op: oct}},
				{{op: repl, old: 0, new: 1}},
				{{op: repl, old: 0, new: 1}, {op: set, new: 7}},
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			before := append([]button(nil), tt.buttons...)
			got := getButtonCombinations(tt.buttons)
			assert.Len(t, got, tt.wantCount)
			assert.Equal(t, before, tt.buttons, "getButtonCombinations() mutated its input")
			seen := make(map[instruction]struct{}, len(got))
			for _, instruction := range got {
				assert.Contains(t, tt.buttons, instruction[0])
				seenEmpty := false
				for _, btn := range instruction {
					if btn.op == "" {
						seenEmpty = true
					} else {
						assert.False(t, seenEmpty, "button follows an empty instruction slot")
					}
				}
				assert.NotContains(t, seen, instruction, "duplicate instruction")
				seen[instruction] = struct{}{}
			}
			if tt.wantInstructions != nil {
				for _, instruction := range tt.wantInstructions {
					assert.Contains(t, got, instruction)
				}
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
			name:  "example input",
			input: "[9] [*9] [/2] [1->9] [oct] [bksp]",
			want:  4268,
		},
	}

	realInput, err := os.ReadFile("../../inputs/day05.txt")
	if err != nil && !os.IsNotExist(err) {
		t.Fatal(err)
	}
	if err == nil {
		tests = append(tests, struct {
			name  string
			input string
			want  int
		}{
			name:  "real input",
			input: strings.TrimSpace(string(realInput)),
			want:  23444,
		})
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := part1(tt.input)
			assert.Equal(t, tt.want, got)
		})
	}
}
