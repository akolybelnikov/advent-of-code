package main

import (
	"fmt"
	"math/bits"
	"os"
	"strings"
)

func main() {
	data, err := os.ReadFile("inputs/day09.txt")
	if err != nil {
		fmt.Fprintln(os.Stderr, "Failed to read input file:", err)
		os.Exit(1)
	}
	fmt.Println("--- Part One ---")
	fmt.Println("Result:", part1(string(data)))
	fmt.Println("--- Part Two ---")
	fmt.Println("Result:", part2(string(data)))
}

const (
	up uint8 = 1 << iota
	right
	down
	left
)

var traces = []struct {
	tile        byte
	connections uint8
	baseTime    int64
}{
	{'|', up | down, 2},
	{'-', left | right, 3},
	{'F', down | right, 5},
	{'7', down | left, 7},
	{'L', up | right, 11},
	{'J', up | left, 13},
}

var directions = []struct {
	dx, dy        int
	out, opposite uint8
}{
	{0, -1, up, down},
	{1, 0, right, left},
	{0, 1, down, up},
	{-1, 0, left, right},
}

// part1 counts original and deduced traces, using 64-bit print times.
func part1(input string) int64 {
	return printTime(repair(input))
}

func printTime(board []string) int64 {
	var total int64
	for y, row := range board {
		for x := range row {
			for _, trace := range traces {
				if row[x] == trace.tile {
					total += trace.baseTime * (1 + int64(y) + 1000*int64(x))
				}
			}
		}
	}
	return total
}

// part2 requires one circuit containing every non-obstruction tile.
func part2(input string) int64 {
	return printTime(repairCircuit(input))
}

func repairCircuit(input string) []string {
	rows := strings.Split(strings.TrimSpace(strings.ReplaceAll(input, "\r\n", "\n")), "\n")
	width := len(rows[0])
	if width == 0 {
		return rows
	}
	// Each bit in a domain represents one of the six possible trace shapes.
	domains := make([]uint8, width*len(rows))
	total := 0
	for y, row := range rows {
		for x := range row {
			i := y*width + x
			if row[x] == '#' {
				continue
			}
			total++
			for k, trace := range traces {
				if row[x] == '.' || row[x] == trace.tile {
					domains[i] |= 1 << k
				}
			}
		}
	}
	solved := solveCircuit(domains, width, total)
	if solved == nil {
		panic("mainboard has no single-circuit repair")
	}
	for y, row := range rows {
		repaired := []byte(row)
		for x := range row {
			if domain := solved[y*width+x]; domain != 0 {
				repaired[x] = traces[bits.TrailingZeros8(domain)].tile
			}
		}
		rows[y] = string(repaired)
	}
	return rows
}

// connectionBounds gives directions shared by every shape and by any shape.
func connectionBounds(domain uint8) (must, may uint8) {
	if domain == 0 {
		return 0, 0
	}
	must = up | right | down | left
	for k, trace := range traces {
		if domain&(1<<k) != 0 {
			must &= trace.connections
			may |= trace.connections
		}
	}
	return must, may
}

func solveCircuit(domains []uint8, width, total int) []uint8 {
	for changed := true; changed; {
		changed = false
		// Adjacent tiles must agree about whether their shared edge connects.
		for i, domain := range domains {
			if domain == 0 {
				continue // Obstruction.
			}
			var required, forbidden uint8
			for _, dir := range directions {
				x, y := i%width+dir.dx, i/width+dir.dy
				if x < 0 || x >= width || y < 0 || y >= len(domains)/width {
					forbidden |= dir.out
					continue
				}
				must, may := connectionBounds(domains[y*width+x])
				if must&dir.opposite != 0 {
					required |= dir.out
				}
				if may&dir.opposite == 0 {
					forbidden |= dir.out
				}
			}
			for k, trace := range traces {
				if trace.connections&required != required || trace.connections&forbidden != 0 {
					domains[i] &^= 1 << k
				}
			}
			if domains[i] == 0 {
				return nil
			}
			changed = changed || domains[i] != domain
		}

		// Mandatory connections form paths. Track their components so an
		// optional edge cannot close a path before it visits every trace.
		parent, size := make([]int, len(domains)), make([]int, len(domains))
		for i := range parent {
			parent[i], size[i] = i, 1
		}
		find := func(i int) int {
			for parent[i] != i {
				parent[i] = parent[parent[i]]
				i = parent[i]
			}
			return i
		}
		for i, domain := range domains {
			must, _ := connectionBounds(domain)
			for _, dir := range directions[1:3] { // Right and down count each edge once.
				if must&dir.out == 0 {
					continue
				}
				j := i + dir.dy*width + dir.dx
				if j < 0 || j >= len(domains) || (dir.out == right && i%width == width-1) {
					return nil
				}
				_, may := connectionBounds(domains[j])
				if may&dir.opposite == 0 {
					return nil
				}
				a, b := find(i), find(j)
				if a == b {
					if size[a] != total {
						return nil
					}
				} else {
					if size[a] < size[b] {
						a, b = b, a
					}
					parent[b] = a
					size[a] += size[b]
				}
			}
		}
		for i, domain := range domains {
			if domain == 0 {
				continue
			}
			must, may := connectionBounds(domain)
			for _, dir := range directions {
				if may&dir.out == 0 || must&dir.out != 0 {
					continue
				}
				j := i + dir.dy*width + dir.dx
				root := find(i)
				if find(j) == root && size[root] < total {
					for k, trace := range traces {
						if trace.connections&dir.out != 0 {
							domains[i] &^= 1 << k
						}
					}
				}
			}
			if domains[i] == 0 {
				return nil
			}
			changed = changed || domains[i] != domain
		}
	}

	// If deductions stall, try the tile with the fewest remaining shapes.
	choice, fewest := -1, 7
	for i, domain := range domains {
		if count := bits.OnesCount8(domain); count > 1 && count < fewest {
			choice, fewest = i, count
		}
	}
	if choice == -1 {
		return domains
	}
	for k := range traces {
		if domains[choice]&(1<<k) != 0 {
			branch := append([]uint8(nil), domains...)
			branch[choice] = 1 << k
			if solved := solveCircuit(branch, width, total); solved != nil {
				return solved
			}
		}
	}
	return nil
}

// repair fills only uniquely determined shapes; ambiguous tiles stay damaged.
func repair(input string) []string {
	rows := strings.Split(strings.TrimSpace(strings.ReplaceAll(input, "\r\n", "\n")), "\n")
	board := make([][]byte, len(rows))
	for y, row := range rows {
		board[y] = []byte(row)
	}

	for changed := true; changed; {
		changed = false
		for y, row := range board {
			for x, tile := range row {
				if tile != '.' {
					continue
				}
				var required, forbidden uint8
				for _, dir := range directions {
					nx, ny := x+dir.dx, y+dir.dy
					if ny < 0 || ny >= len(board) || nx < 0 || nx >= len(board[ny]) || board[ny][nx] == '#' {
						forbidden |= dir.out
						continue
					}
					// Known neighbors must agree on both connections and gaps.
					for _, neighbor := range traces {
						if board[ny][nx] == neighbor.tile {
							if neighbor.connections&dir.opposite != 0 {
								required |= dir.out
							} else {
								forbidden |= dir.out
							}
							break
						}
					}
				}

				var shape byte
				matches := 0
				for _, trace := range traces {
					if trace.connections&required == required && trace.connections&forbidden == 0 {
						shape = trace.tile
						matches++
					}
				}
				if matches == 1 {
					row[x] = shape
					changed = true
				}
			}
		}
		// Newly repaired tiles can force earlier tiles on the next pass.
	}
	for y, row := range board {
		rows[y] = string(row)
	}
	return rows
}
