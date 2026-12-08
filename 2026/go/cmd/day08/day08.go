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
	fmt.Println("Result:", part2(seed, int64(start)+100000000000000, end-start))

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
func part2(seed string, start int64, length int) string {
	var password strings.Builder
	for i := 0; i < length; i++ {
		password.WriteByte(charAt(seed, start+int64(i)))
	}
	return password.String()
}

func charAt(seed string, position int64) byte {
	index := position - 1
	seedLength := int64(len(seed))

	for index >= seedLength {
		low, high := int64(0), int64(1)
		for seedLength+high*(high+1)/2 <= index {
			high *= 2
		}
		for low+1 < high {
			mid := low + (high-low)/2
			if seedLength+mid*(mid+1)/2 > index {
				high = mid
			} else {
				low = mid
			}
		}

		offset := index - (seedLength + (high-1)*high/2)
		index = 2*high - 2 - offset
	}
	return seed[index]
}
