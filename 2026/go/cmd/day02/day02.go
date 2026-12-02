package main

import (
	"fmt"
	"os"
	"strings"
)

func main() {
	data, err := os.ReadFile("inputs/day02.txt")
	if err != nil {
		fmt.Println("Failed to read input file.", err)
		os.Exit(0)
	}
	input := strings.Trim(string(data), " \n\t\r ")

	fmt.Println("--- Part One ---")
	fmt.Println("Result:", part1(input))

	fmt.Println("--- Part Two ---")
	fmt.Println("Result:", part2(input))

	os.Exit(0)
}

// part one
func part1(input string) int {
	instr := mapInstruction(input)
	fmt.Println(instr)
	return 0
}

// part two
func part2(input string) int {
	instr := mapInstruction(input)
	fmt.Println(instr)
	return 0
}

func mapInstruction(inst string) []uint8 {
	res := make([]uint8, 0, len(inst))
	for _, ch := range inst {
		switch ch {
		case 'r':
			res = append(res, 0)
		case 'o':
			res = append(res, 1)
		case 'y':
			res = append(res, 2)
		case 'g':
			res = append(res, 3)
		case 'b':
			res = append(res, 4)
		case 'v':
			res = append(res, 5)
		default:
		}
	}

	return res
}
