package main

import (
	"fmt"
	"os"
	"sync"

	"github.com/akolybelnikov/advent-of-code/2026/go/internal/utils"
)

func main() {
	data, err := os.ReadFile("inputs/day03.txt")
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
	for i := 0; i < len(lines)-1; i++ {
		for j := 0; j < len(lines[i])-1; j++ {
			if lines[i][j] == '#' {
				wg.Go(func() {
					results <- findSquaresForCoordinate(j, i, &lines)
				})
			}
		}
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

func findSquaresForCoordinate(x, y int, lines *[]string) int {
	var res int
	for j := x + 1; j < len((*lines)[y]); j++ {
		if (*lines)[y][j] == '#' {
			dist := j - x
			if y+dist < len((*lines)) && (*lines)[y+dist][x] == '#' && (*lines)[y+dist][j] == '#' {
				res++
			}
		}
	}

	return res
}

// part two
func part2(input string) int {
	lines, err := utils.ParseLines(input)
	if err != nil {
		fmt.Println(err)
		return 0
	}
	var res int
	var wg sync.WaitGroup
	results := make(chan int)
	for i := 0; i < len(lines)-1; i++ {
		for j := 0; j < len(lines[i])-1; j++ {
			if lines[i][j] == '#' {
				wg.Go(func() {
					res := findTiltedSquaresForCoordinate(j, i, &lines)
					if res > 0 {
						results <- res
					}
				})
			}
		}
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

func findTiltedSquaresForCoordinate(x, y int, lines *[]string) int {
	var res int
	for i := 0; i <= y; i++ {
		for j := x + 1; j < len((*lines)[i]); j++ {
			if (*lines)[i][j] == '#' {
				x1 := (y - i) + j
				y1 := (j - x) + i
				x2 := (y - i) + x
				y2 := (j - x) + y
				if x1 < len((*lines)[i]) && y2 < len((*lines)) && (*lines)[y1][x1] == '#' && (*lines)[y2][x2] == '#' {
					res++
				}
			}
		}
	}

	return res
}
