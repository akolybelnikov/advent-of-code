package main

import (
	"bufio"
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"
)

func main() {
	data, err := os.ReadFile("inputs/day01.txt")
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
	fqs := make(map[string]int)
    scanner := bufio.NewScanner(strings.NewReader(input))
    for scanner.Scan() {
		line := scanner.Text()
        if line != "" {
			line = strings.Trim(line, " \n\r\t ")
			fqs[line]++
		}
	}
	keys := make([]string, 0, len(fqs))
	for key, _ := range fqs {
		keys = append(keys, key)
	}
	sort.Slice(keys, func(i, j int) bool {
		return fqs[keys[i]] < fqs[keys[j]]
	})

	result := 1
	for i := 0; i < 3; i++ {
		num, err := strconv.Atoi(keys[i])
		if err != nil {
			fmt.Println(err)
			return 0
		}
		result *= num
	}
	return result
}

// part two
func part2(input string) int {
	return 0
}
