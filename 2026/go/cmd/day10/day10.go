package main

import (
	"fmt"
	"math/bits"
	"os"
	"strings"
)

func main() {
	data, err := os.ReadFile("inputs/day10.txt")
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

// part1 multiplies the minimum total movement for each independent region.
func part1(input string) int64 {
	input = strings.TrimSpace(strings.ReplaceAll(input, "\r\n", "\n"))
	if input == "" {
		return 0
	}
	product := int64(1)
	for region := range strings.SplitSeq(input, "\n\n") {
		product *= int64(minInstructions(strings.Split(region, "\n")))
	}
	return product
}

type point struct{ x, y int }

// minInstructions assigns each robot a different shelter at minimum total cost.
func minInstructions(grid []string) int {
	var robots, shelters []point
	for y, row := range grid {
		for x := range row {
			switch row[x] {
			case '@':
				robots = append(robots, point{x, y})
			case 'S':
				shelters = append(shelters, point{x, y})
			}
		}
	}

	// Robots are interchangeable. If routes interfere, their remaining routes
	// can be exchanged: only the occupied shelters matter, not robot identities.
	// Thus a minimum-distance assignment also gives the minimum legal movement.
	costs := make([][]int, len(robots))
	for i, robot := range robots {
		dist := distances(grid, robot)
		for _, shelter := range shelters {
			costs[i] = append(costs[i], dist[shelter.y][shelter.x])
		}
	}

	// A set bit marks a used shelter. With k bits set, the first k robots
	// have been assigned; try every reachable, unused shelter for robot k.
	const infinity = int(^uint(0) >> 1)
	dp := make([]int, 1<<len(shelters))
	for mask := 1; mask < len(dp); mask++ {
		dp[mask] = infinity
	}
	best := infinity
	for mask, cost := range dp {
		if cost == infinity {
			continue
		}
		robot := bits.OnesCount(uint(mask))
		if robot == len(robots) {
			best = min(best, cost)
			continue
		}
		for shelter, distance := range costs[robot] {
			if mask&(1<<shelter) == 0 && distance >= 0 {
				next := mask | (1 << shelter)
				dp[next] = min(dp[next], cost+distance)
			}
		}
	}
	if best == infinity {
		panic("region has no assignment of robots to reachable shelters")
	}
	return best
}

// distances uses BFS, marking cells when enqueued so each is visited once.
// Other robots are traversable here because assignments ignore robot identity.
func distances(grid []string, start point) [][]int {
	dist := make([][]int, len(grid))
	for y, row := range grid {
		dist[y] = make([]int, len(row))
		for x := range row {
			dist[y][x] = -1
		}
	}
	dist[start.y][start.x] = 0
	queue := []point{start}
	for head := 0; head < len(queue); head++ {
		p := queue[head]
		for _, step := range [...]point{{0, -1}, {1, 0}, {0, 1}, {-1, 0}} {
			next := point{p.x + step.x, p.y + step.y}
			if next.y < 0 || next.y >= len(grid) || next.x < 0 || next.x >= len(grid[next.y]) {
				continue
			}
			if grid[next.y][next.x] == '#' || dist[next.y][next.x] != -1 {
				continue
			}
			dist[next.y][next.x] = dist[p.y][p.x] + 1
			queue = append(queue, next)
		}
	}
	return dist
}

// part2 multiplies the shortest broadcast sequence lengths for all regions.
func part2(input string) int64 {
	input = strings.TrimSpace(strings.ReplaceAll(input, "\r\n", "\n"))
	if input == "" {
		return 0
	}
	product := int64(1)
	for region := range strings.SplitSeq(input, "\n\n") {
		product *= int64(minBroadcasts(strings.Split(region, "\n")))
	}
	return product
}
