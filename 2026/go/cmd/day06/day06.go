package main

import (
	"fmt"
	"os"
	"slices"
	"sort"
	"strconv"
	"strings"

	"github.com/akolybelnikov/advent-of-code/2026/go/internal/utils"
)

func main() {
	data, err := os.ReadFile("inputs/day06.txt")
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
	var res string
	lines, err := utils.ParseLines(input)
	if err != nil {
		fmt.Println(err)
		return 0
	}
	matrix := makeAdjacencyMatrix(lines)
	corners := findCorners(matrix)

	corner := corners[0]
	paths := make([][]string, 0, 3)
	for i := 1; i < len(corners); i++ {
		path := dfs(corner, corners[i], matrix)
		paths = append(paths, path)
	}

	sort.Slice(paths, func(i, j int) bool {
		return len(paths[i]) > len(paths[j])
	})

	farthestCorner := paths[0][len(paths[0])-1]
	edge1 := paths[1]
	edge2 := dfs(farthestCorner, paths[2][len(paths[2])-1], matrix)

	mid1 := edge1[len(edge1)/2]
	mid2 := edge2[len(edge2)/2]
	midpath := dfs(mid1, mid2, matrix)
	res = midpath[len(midpath)/2]

	answer, err := strconv.Atoi(res)
	if err != nil {
		fmt.Println(err)
		return 0
	}

	return answer
}

// part two
func part2(input string) string {
	lines, err := utils.ParseLines(input)
	if err != nil {
		fmt.Println(err)
		return ""
	}

	matrix := makeAdjacencyMatrix(lines)
	corners := findCorners(matrix)

	// Coordinates are (y, x).
	known := map[string][2]int{
		"1": {47, 30},
		"2": {29, 59},
		"3": {56, 35},
	}

	anchor := known["1"]
	var sum, difference int
	var foundSum, foundDifference bool

	for _, corner := range corners {
		distances := bfsDistances(corner, matrix)

		anchorDistance, anchorOK := distances["1"]
		targetDistance, targetOK := distances["2026"]
		if !anchorOK || !targetOK {
			fmt.Println("Known node or target is unreachable")
			return ""
		}

		topLeft, topRight := true, true

		for id, position := range known {
			distance, ok := distances[id]
			if !ok {
				fmt.Println("Known node is unreachable:", id)
				return ""
			}

			delta := distance - anchorDistance
			dy := position[0] - anchor[0]
			dx := position[1] - anchor[1]

			// From top-left, distance changes by dy + dx.
			if delta != dy+dx {
				topLeft = false
			}

			// From top-right, distance changes by dy - dx.
			if delta != dy-dx {
				topRight = false
			}
		}

		delta := targetDistance - anchorDistance

		if topLeft {
			sum = anchor[0] + anchor[1] + delta
			foundSum = true
		}

		if topRight {
			difference = anchor[0] - anchor[1] + delta
			foundDifference = true
		}
	}

	if !foundSum || !foundDifference {
		fmt.Println("Could not identify the top corners")
		return ""
	}

	if (sum+difference)%2 != 0 {
		fmt.Println("Distances do not produce integer coordinates")
		return ""
	}

	y := (sum + difference) / 2
	x := (sum - difference) / 2

	return fmt.Sprintf("%d,%d", y, x)
}

func makeAdjacencyMatrix(lines []string) map[string]map[string]any {
	matrix := make(map[string]map[string]any, 0)
	for _, line := range lines {
		parts := strings.Split(line, "-")
		var adjacent map[string]any
		if m, ok := matrix[parts[0]]; !ok {
			adjacent = make(map[string]any, 0)
		} else {
			adjacent = m
		}
		split := strings.SplitSeq(parts[1], ",")
		for id := range split {
			adjacent[id] = struct{}{}
			var adjMatrix map[string]any
			if am, ok := matrix[id]; !ok {
				adjMatrix = make(map[string]any, 0)
			} else {
				adjMatrix = am
			}
			adjMatrix[parts[0]] = struct{}{}
			matrix[id] = adjMatrix
		}
		matrix[parts[0]] = adjacent
	}
	return matrix
}

func findCorners(matrix map[string]map[string]any) []string {
	corners := make([]string, 0)
	for id, ids := range matrix {
		if len(ids) == 2 {
			corners = append(corners, id)
		}
	}

	return corners
}

func dfs(start, target string, matrix map[string]map[string]any) []string {
	visited := map[string]bool{start: true}
	parent := make(map[string]string)
	visited[start] = true
	queue := []string{start}

	for head := 0; head < len(queue); head++ {
		current := queue[head]
		if current == target {
			path := []string{current}

			for current != start {
				current = parent[current]
				path = append(path, current)
			}

			slices.Reverse(path)
			return path
		}

		for next := range matrix[current] {
			if visited[next] {
				continue
			}

			visited[next] = true
			parent[next] = current
			queue = append(queue, next)
		}
	}

	return nil
}

// Returns shortest distances in moves, rather than counts of path nodes.
func bfsDistances(
	start string,
	matrix map[string]map[string]any,
) map[string]int {
	distances := map[string]int{start: 0}
	queue := []string{start}

	for head := 0; head < len(queue); head++ {
		current := queue[head]

		for next := range matrix[current] {
			if _, visited := distances[next]; visited {
				continue
			}

			distances[next] = distances[current] + 1
			queue = append(queue, next)
		}
	}

	return distances
}
