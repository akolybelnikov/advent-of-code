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
	var res, cur int
	for _, v := range instr {
		if v == cur {
			res += 6
		} else if v > cur {
			res += v - cur
		} else {
			res += 6 - cur + v
		}
		cur = v
	}

	return res
}

// part two
func part2(_ string) int {
	// instr := mapInstruction(input)
	// fmt.Println(instr)
	return 0
}

func mapInstruction(inst string) []int {
	res := make([]int, 0, len(inst))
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
