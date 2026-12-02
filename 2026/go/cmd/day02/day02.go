package main

import (
	"fmt"
	"os"
	"sort"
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
	instr := mapInstructions1(input)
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
func part2(input string) int {
	instr := mapInstructions2(input)
	keys := make([]int, 0, len(instr))
	for k := range instr {
		keys = append(keys, k)
	}
	sort.Sort(sort.Reverse(sort.IntSlice(keys)))

	var res, cur int

	// If instructions have 'r', we need to make the adjustments because the slice is sorted in reverse order
	if n, ok := instr[0]; ok {
		res += n * 6
		keys = keys[:len(keys)-1]
	}

	for _, k := range keys {
		if cur == 0 {
			res += keys[0]
			cur = keys[0]
		} else {
			res += 6 - cur + k
			cur = k
		}
		
		res += (instr[k]-1) * 6
	}

	return res
}

func mapInstructions1(inst string) []int {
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

func mapInstructions2(inst string) map[int]int {
	res := make(map[int]int, len(inst))
	for _, ch := range inst {
		switch ch {
		case 'r':
			res[0]++
		case 'o':
			res[1]++
		case 'y':
			res[2]++
		case 'g':
			res[3]++
		case 'b':
			res[4]++
		case 'v':
			res[5]++
		default:
		}
	}

	return res
}
