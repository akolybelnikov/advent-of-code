package main

import (
	"fmt"
	"os"
	"strings"
)

const (
	start = 1666
	end   = start + 16
	seed  = "vfdshmpk"
)

func main() {
	data, err := os.ReadFile("inputs/day08.txt")
	if err != nil {
		fmt.Println("Failed to read input file.", err)
		os.Exit(0)
	}
	input := string(data)
	fmt.Println(input)

	fmt.Println("--- Part One ---")
	fmt.Println("Result:", part1(seed, start, end))

	fmt.Println("--- Part Two ---")
	fmt.Println("Result:", part2())

	os.Exit(0)
}

// part one
func part1(seed string, start, end int) string {
	b := strings.Builder{}
	b.WriteString(seed)
	index := 0
	for b.Len() < end {
		cur := b.String()
		for i := index * 2; i >= index; i-- {
			b.WriteByte(cur[i])
		}
		index++
	}
	res := b.String()

	return res[start-1 : end-1]
}

// part two
func part2() int {
	return 0
}
