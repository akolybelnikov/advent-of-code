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

func frequencies(input string) (map[string]int, []string) {
	fqs := make(map[string]int)
	scanner := bufio.NewScanner(strings.NewReader(input))
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line != "" {
			fqs[line]++
		}
	}

	keys := make([]string, 0, len(fqs))
	for key := range fqs {
		keys = append(keys, key)
	}

	return fqs, keys
}

func multiplyFirstThree(keys []string) int {
	if len(keys) < 3 {
		return 0
	}

	result := 1
	for _, key := range keys[:3] {
		num, err := strconv.Atoi(key)
		if err != nil {
			fmt.Println(err)
			return 0
		}
		result *= num
	}
	return result
}

// part one
func part1(input string) int {
	fqs, keys := frequencies(input)
	sort.Slice(keys, func(i, j int) bool {
		return fqs[keys[i]] > fqs[keys[j]]
	})
	return multiplyFirstThree(keys)
}

// part two
func part2(input string) int {
	fqs, keys := frequencies(input)
	sort.Slice(keys, func(i, j int) bool {
		return fqs[keys[i]] < fqs[keys[j]]
	})
	return multiplyFirstThree(keys)
}
