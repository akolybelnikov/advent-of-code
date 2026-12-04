package main

import (
	"fmt"
	"os"
	"strings"
	"sync"

	"github.com/akolybelnikov/advent-of-code/2026/go/internal/utils"
)

func main() {
	data, err := os.ReadFile("inputs/day04.txt")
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
func part1(input string) int {
	lines, err := utils.ParseLines(input)
	if err != nil {
		fmt.Println(err)
		return 0
	}
	var res int
	var wg sync.WaitGroup
	results := make(chan int)
	for _, line := range lines {
		wg.Go(func() {
			results <- findShortestInstruction(line)
		})
	}

	go func() {
		wg.Wait()
		close(results)
	}()

	for num := range results {
		res += num
	}

	return res
}

// part two
func part2(input string) int {
	line := strings.ReplaceAll(input, "\n", "")

	return findShortestInstruction(line)
}

func findShortestInstruction(line string) (res int) {
	for i := 1; i <= len(line); i++ {
		instruction := make([]rune, i)
		var conflict bool
		for j, color := range line {
			if conflict {
				break
			}
			if color == '?' {
				continue
			}
			pos := j % i
			switch instruction[pos] {
			case 0:
				instruction[pos] = color
			case color:
				continue
			default:
				conflict = true
			}
		}
		if !conflict {
			res = len(instruction)
			return
		}
	}

	return
}
