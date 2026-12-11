package main

import (
	"fmt"
	"os"
	"sort"

	"github.com/akolybelnikov/advent-of-code/2026/go/internal/utils"
)

type op int

const (
	add op = iota
	addifgreater
	addifless
	subtract
	subtractifgreater
	subtractifless
)

const acc int64 = 2026

type instruction struct {
	operation  op
	operand    int64
	comparator int64
}

type interval struct {
	low  int64
	high int64
}

func main() {
	data, err := os.ReadFile("inputs/day11.txt")
	if err != nil {
		fmt.Println("Failed to read input file.", err)
		os.Exit(0)
	}
	input := string(data)

	fmt.Println("--- Part One ---")
	fmt.Println("Result:", part1(input))

	fmt.Println("--- Part Two ---")
	fmt.Println("Result:", part2(input))

	os.Exit(0)
}

// part one
func part1(input string) int64 {
	return run(acc, parseInput(input))
}

// part two
func part2(input string) int64 {
	program := parseInput(input)
	possible := []interval{{low: acc, high: acc}}

	for i := len(program) - 1; i >= 0; i-- {
		possible = reverse(program[i], possible)
	}

	var count int64
	for _, current := range normalize(possible) {
		count += current.high - current.low + 1
	}
	return count
}

func parseInput(input string) []instruction {
	lines, err := utils.ParseLines(input)
	if err != nil {
		fmt.Println("Failed to parse input.", err)
		os.Exit(1)
	}

	program := make([]instruction, 0, len(lines))
	for _, line := range lines {
		instruction, err := parseInstruction(line)
		if err != nil {
			fmt.Println("Failed to parse line:", err)
			os.Exit(1)
		}
		program = append(program, instruction)
	}
	return program
}

func matches(line, pattern string, args ...any) bool {
	n, err := fmt.Sscanf(line, pattern, args...)
	return err == nil && n == len(args)
}

func parseInstruction(line string) (instruction, error) {
	var result instruction
	switch {
	case matches(line, "acc = acc + %d if acc < %d", &result.operand, &result.comparator):
		result.operation = addifless
	case matches(line, "acc = acc + %d if acc > %d", &result.operand, &result.comparator):
		result.operation = addifgreater
	case matches(line, "acc = acc + %d", &result.operand):
		result.operation = add
	case matches(line, "acc = %d - acc if acc < %d", &result.operand, &result.comparator):
		result.operation = subtractifless
	case matches(line, "acc = %d - acc if acc > %d", &result.operand, &result.comparator):
		result.operation = subtractifgreater
	case matches(line, "acc = %d - acc", &result.operand):
		result.operation = subtract
	default:
		return instruction{}, fmt.Errorf("unrecognized instruction %q", line)
	}
	return result, nil
}

func run(start int64, program []instruction) int64 {
	res := start

	for _, instruction := range program {
		switch instruction.operation {
		case add:
			res += instruction.operand
		case addifgreater:
			if res > instruction.comparator {
				res += instruction.operand
			}
		case addifless:
			if res < instruction.comparator {
				res += instruction.operand
			}
		case subtract:
			res = instruction.operand - res
		case subtractifgreater:
			if res > instruction.comparator {
				res = instruction.operand - res
			}
		case subtractifless:
			if res < instruction.comparator {
				res = instruction.operand - res
			}
		default:
			fmt.Println("Unknown operation:", instruction.operation)
			os.Exit(1)
		}
	}

	return res
}

func reverse(instruction instruction, targets []interval) []interval {
	shifted := func(amount int64) []interval {
		result := make([]interval, 0, len(targets))
		for _, target := range targets {
			result = append(result, interval{low: target.low + amount, high: target.high + amount})
		}
		return result
	}
	reflected := func() []interval {
		result := make([]interval, 0, len(targets))
		for _, target := range targets {
			result = append(result, interval{
				low:  instruction.operand - target.high,
				high: instruction.operand - target.low,
			})
		}
		return result
	}

	switch instruction.operation {
	case add:
		return shifted(-instruction.operand)
	case subtract:
		return reflected()
	case addifless:
		return normalize(append(
			lessThan(shifted(-instruction.operand), instruction.comparator),
			atLeast(targets, instruction.comparator)...,
		))
	case addifgreater:
		return normalize(append(
			greaterThan(shifted(-instruction.operand), instruction.comparator),
			atMost(targets, instruction.comparator)...,
		))
	case subtractifless:
		return normalize(append(
			lessThan(reflected(), instruction.comparator),
			atLeast(targets, instruction.comparator)...,
		))
	case subtractifgreater:
		return normalize(append(
			greaterThan(reflected(), instruction.comparator),
			atMost(targets, instruction.comparator)...,
		))
	default:
		return nil
	}
}

func lessThan(values []interval, threshold int64) []interval {
	result := make([]interval, 0, len(values))
	for _, current := range values {
		if current.low >= threshold {
			continue
		}
		if current.high >= threshold {
			current.high = threshold - 1
		}
		result = append(result, current)
	}
	return result
}

func atLeast(values []interval, threshold int64) []interval {
	result := make([]interval, 0, len(values))
	for _, current := range values {
		if current.high < threshold {
			continue
		}
		if current.low < threshold {
			current.low = threshold
		}
		result = append(result, current)
	}
	return result
}

func greaterThan(values []interval, threshold int64) []interval {
	result := make([]interval, 0, len(values))
	for _, current := range values {
		if current.high <= threshold {
			continue
		}
		if current.low <= threshold {
			current.low = threshold + 1
		}
		result = append(result, current)
	}
	return result
}

func atMost(values []interval, threshold int64) []interval {
	result := make([]interval, 0, len(values))
	for _, current := range values {
		if current.low > threshold {
			continue
		}
		if current.high > threshold {
			current.high = threshold
		}
		result = append(result, current)
	}
	return result
}

func normalize(values []interval) []interval {
	if len(values) == 0 {
		return nil
	}

	sort.Slice(values, func(i, j int) bool {
		if values[i].low == values[j].low {
			return values[i].high < values[j].high
		}
		return values[i].low < values[j].low
	})

	merged := make([]interval, 0, len(values))
	merged = append(merged, values[0])
	for _, current := range values[1:] {
		last := &merged[len(merged)-1]
		if last.high == int64(1<<63-1) || current.low <= last.high+1 {
			if current.high > last.high {
				last.high = current.high
			}
		} else {
			merged = append(merged, current)
		}
	}
	return merged
}
