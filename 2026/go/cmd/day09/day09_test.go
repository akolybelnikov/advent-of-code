package main

import (
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestExamples(t *testing.T) {
	tests := []struct {
		name, input, repaired string
		total                 int64
		circuit               string
		circuitTime           int64
	}{
		{
			name: "partially repairable",
			input: `...#..
......
F...F.
L..7..
......
...#..`,
			repaired: `F-7#F7
L.....
F..JF.
L..7..
F.....
L-J#LJ`,
			total: 290521,
			circuit: `F-7#F7
L7|FJ|
FJLJFJ
L7F7L7
FJ|L7|
L-J#LJ`,
			circuitTime: 662985,
		},
		{
			name: "already intact",
			input: `F-7
|#|
L-J`,
			repaired: `F-7
|#|
L-J`,
			total: 50104,
			circuit: `F-7
|#|
L-J`,
			circuitTime: 50104,
		},
		{
			name: "cascading deductions",
			input: `..........
.|.F..|...
..|....-..
...L.F-..J
L...#...-.
.....-...|
..7#L..|..
|.........
..||..-.-.
..........`,
			repaired: `F7F-.....7
|||F..|L..
..||FJL-..
...LJF-..J
L..7#L..-7
F..JF-.F7|
|F7#L..|||
|||F...JLJ
||||..---7
LJLJL----J`,
			total: 1853455,
			circuit: `F7F-7F7F-7
|||FJ||L7|
||||FJL-J|
|LJLJF---J
L--7#L---7
F--JF-7F7|
|F7#L7||||
|||F7|LJLJ
|||||L---7
LJLJL----J`,
			circuitTime: 2663193,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.repaired, strings.Join(repair(tt.input), "\n"))
			assert.Equal(t, tt.total, part1(tt.input))
			// Reaching the fixed point again must not change any tiles.
			assert.Equal(t, tt.repaired, strings.Join(repair(tt.repaired), "\n"))
			assert.Equal(t, tt.circuit, strings.Join(repairCircuit(tt.input), "\n"))
			assert.Equal(t, tt.circuitTime, part2(tt.input))
		})
	}
}

func TestRepairEdges(t *testing.T) {
	tests := []struct {
		name, input, repaired string
		total                 int64
	}{
		{"empty", "", "", 0},
		{"obstructions", "##\n##", "##\n##", 0},
		{"boundaries and CRLF", "..\r\n..\r\n", "F7\nLJ", 20060},
		{"leave ambiguous tiles", "....\n....\n....\n....", "F..7\n....\n....\nL..J", 60108},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.repaired, strings.Join(repair(tt.input), "\n"))
			assert.Equal(t, tt.total, part1(tt.input))
		})
	}
}

func TestLargePrintTime(t *testing.T) {
	// 70 by 70 independent 2x2 loops. A loop at (x,y) costs
	// 36*(1+y+1000*x) + 20024, giving this sum across the board.
	input := strings.Repeat(strings.Repeat("F7", 70)+"\n"+strings.Repeat("LJ", 70)+"\n", 70)
	assert.Equal(t, int64(12282065600), part1(input))
}

func TestSolution(t *testing.T) {
	data, err := os.ReadFile("../../inputs/day09.txt")
	if err != nil {
		t.Fatal(err)
	}
	// Regression value calculated locally; not yet verified by submission.
	assert.Equal(t, int64(8020142987), part1(string(data)))
	assert.Equal(t, int64(8785514260), part2(string(data)))
	assertSingleCircuit(t, repairCircuit(string(data)))
}

func TestCircuitConstraints(t *testing.T) {
	t.Run("avoid separate small loops", func(t *testing.T) {
		assert.Equal(t, "F--7\nL--J", strings.Join(repairCircuit("....\n...."), "\n"))
		assert.Equal(t, int64(78078), part2("....\n...."))
	})
	t.Run("search an ambiguous board", func(t *testing.T) {
		assertSingleCircuit(t, repairCircuit("....\n....\n....\n...."))
	})
	t.Run("reject disconnected closed loops", func(t *testing.T) {
		assert.Panics(t, func() { part2("F7F7\nLJLJ") })
	})
	t.Run("empty", func(t *testing.T) {
		assert.Zero(t, part2(""))
	})
}

// Check connectivity independently of the solver's component bookkeeping.
func assertSingleCircuit(t *testing.T, board []string) {
	t.Helper()
	width := len(board[0])
	masks := make(map[int]uint8)
	start := 0
	for y, row := range board {
		for x := range row {
			if row[x] == '#' {
				continue
			}
			for _, trace := range traces {
				if row[x] == trace.tile {
					masks[y*width+x] = trace.connections
				}
			}
			if masks[y*width+x] == 0 {
				t.Fatalf("unrepaired tile at (%d,%d)", x, y)
			}
			start = y*width + x
		}
	}
	seen := map[int]bool{start: true}
	queue := []int{start}
	for head := 0; head < len(queue); head++ {
		i := queue[head]
		for _, dir := range directions {
			if masks[i]&dir.out == 0 {
				continue
			}
			x, y := i%width+dir.dx, i/width+dir.dy
			if x < 0 || x >= width || y < 0 || y >= len(board) {
				t.Fatal("trace leaves the board")
			}
			j := y*width + x
			if masks[j]&dir.opposite == 0 {
				t.Fatal("neighboring traces disagree")
			}
			if !seen[j] {
				seen[j] = true
				queue = append(queue, j)
			}
		}
	}
	assert.Len(t, seen, len(masks), "all traces must belong to one circuit")
}
