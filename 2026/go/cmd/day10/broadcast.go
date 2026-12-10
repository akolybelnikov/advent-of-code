package main

import (
	"container/heap"
	"encoding/binary"
)

// Each robot gets a small movement table containing only its reachable cells.
// A blocked instruction stays on the same cell, including inside shelters.
type arena struct {
	cells []point
	next  [][4]int
	prev  [][4][]int
	goals []int
	start int
}

func robotArena(grid []string, start point) arena {
	dist := distances(grid, start)
	a := arena{}
	ids := make(map[point]int)
	for y, row := range grid {
		for x := range row {
			if dist[y][x] < 0 {
				continue
			}
			p := point{x, y}
			ids[p] = len(a.cells)
			a.cells = append(a.cells, p)
			if row[x] == 'S' {
				a.goals = append(a.goals, ids[p])
			}
		}
	}
	a.start = ids[start]
	a.next = make([][4]int, len(a.cells))
	a.prev = make([][4][]int, len(a.cells))
	for i, p := range a.cells {
		for d, step := range [...]point{{0, -1}, {1, 0}, {0, 1}, {-1, 0}} {
			j, ok := ids[point{p.x + step.x, p.y + step.y}]
			if !ok {
				j = i
			}
			a.next[i][d] = j
			if j != i {
				a.prev[j][d] = append(a.prev[j][d], i)
			}
			// Staying may also be caused by another robot blocking this one.
			a.prev[i][d] = append(a.prev[i][d], i)
		}
	}
	return a
}

// movePair applies one simultaneous instruction, including blocked followers.
func movePair(a, b arena, x, y, d int) (int, int) {
	nx, ny := a.next[x][d], b.next[y][d]
	if a.cells[nx] == b.cells[y] && ny == y {
		nx = x
	}
	if b.cells[ny] == a.cells[x] && nx == x {
		ny = y
	}
	return nx, ny
}

type pairBound struct {
	i, j, width int
	dist        []int
}

// Reverse BFS computes remaining distances for every position of a pair.
// For shared arenas with other robots, allow either robot to wait: a removed
// robot could have blocked it. This relaxation keeps the bound admissible.
func pairDistances(a, b arena, i, j int, allowWaiting bool) pairBound {
	p := pairBound{i: i, j: j, width: len(b.cells), dist: make([]int, len(a.cells)*len(b.cells))}
	for k := range p.dist {
		p.dist[k] = -1
	}
	var queue []int
	for _, x := range a.goals {
		for _, y := range b.goals {
			if a.cells[x] != b.cells[y] {
				key := x*p.width + y
				p.dist[key] = 0
				queue = append(queue, key)
			}
		}
	}
	for head := 0; head < len(queue); head++ {
		key := queue[head]
		x, y := key/p.width, key%p.width
		for d := range 4 {
			for _, px := range a.prev[x][d] {
				for _, py := range b.prev[y][d] {
					previous := px*p.width + py
					if p.dist[previous] >= 0 || a.cells[px] == b.cells[py] {
						continue
					}
					nx, ny := movePair(a, b, px, py, d)
					canReach := nx == x && ny == y
					if allowWaiting {
						canReach = (a.next[px][d] == x || px == x) && (b.next[py][d] == y || py == y)
					}
					if canReach {
						p.dist[previous] = p.dist[key] + 1
						queue = append(queue, previous)
					}
				}
			}
		}
	}
	return p
}

// Fixed-width cell IDs make a compact, comparable key for the whole group.
func broadcastKey(positions []int) string {
	key := make([]byte, 4*len(positions))
	for i, p := range positions {
		binary.LittleEndian.PutUint32(key[4*i:], uint32(p))
	}
	return string(key)
}

func minBroadcasts(grid []string) int {
	var arenas []arena
	var start []int
	for y, row := range grid {
		for x := range row {
			if row[x] == '@' {
				a := robotArena(grid, point{x, y})
				arenas = append(arenas, a)
				start = append(start, a.start)
			}
		}
	}
	if len(arenas) == 0 {
		return 0
	}
	if len(arenas) == 1 {
		dist := distances(grid, arenas[0].cells[start[0]])
		best := int(^uint(0) >> 1)
		for _, goal := range arenas[0].goals {
			p := arenas[0].cells[goal]
			best = min(best, dist[p.y][p.x])
		}
		if best == int(^uint(0)>>1) {
			panic("robot cannot reach a shelter")
		}
		return best
	}
	var bounds []pairBound
	for i := range arenas {
		for j := i + 1; j < len(arenas); j++ {
			allowWaiting := false
			for k := range arenas {
				if k != i && k != j && (arenas[k].cells[0] == arenas[i].cells[0] || arenas[k].cells[0] == arenas[j].cells[0]) {
					allowWaiting = true
				}
			}
			bounds = append(bounds, pairDistances(arenas[i], arenas[j], i, j, allowWaiting))
		}
	}
	estimate := func(positions []int) int {
		// Every pair must finish, so their largest lower bound applies to the
		// whole group. Zero means all robots occupy distinct shelters.
		h := 0
		for _, p := range bounds {
			d := p.dist[positions[p.i]*p.width+positions[p.j]]
			if d < 0 {
				return -1 // Even this pair cannot finish together.
			}
			h = max(h, d)
		}
		return h
	}

	// A* explores the smallest (instructions so far + lower bound) first;
	// an admissible bound guarantees the first completed state is optimal.
	key := broadcastKey(start)
	best := map[string]int{key: 0}
	queue := &broadcastQueue{{key: key, remaining: estimate(start)}}
	for queue.Len() > 0 {
		current := heap.Pop(queue).(broadcastState)
		if best[current.key] != current.steps || current.remaining < 0 {
			continue
		}
		if current.remaining == 0 {
			return current.steps
		}
		positions := make([]int, len(arenas))
		for i := range positions {
			positions[i] = int(binary.LittleEndian.Uint32([]byte(current.key[4*i:])))
		}
		for d := range 4 {
			next := make([]int, len(positions))
			for i, a := range arenas {
				next[i] = a.next[positions[i]][d]
			}
			// Propagate blocking from the front of a line of robots to its back.
			for changed := true; changed; {
				changed = false
				for i, a := range arenas {
					if next[i] == positions[i] {
						continue
					}
					for j, b := range arenas {
						if i != j && next[j] == positions[j] && a.cells[next[i]] == b.cells[positions[j]] {
							next[i] = positions[i]
							changed = true
							break
						}
					}
				}
			}
			key := broadcastKey(next)
			steps := current.steps + 1
			if old, seen := best[key]; seen && old <= steps {
				continue
			}
			if h := estimate(next); h >= 0 {
				best[key] = steps
				heap.Push(queue, broadcastState{key: key, steps: steps, remaining: h})
			}
		}
	}
	panic("region has no broadcast sequence leading to shelters")
}

type broadcastState struct {
	key              string
	steps, remaining int
}

type broadcastQueue []broadcastState

func (q broadcastQueue) Len() int { return len(q) }
func (q broadcastQueue) Less(i, j int) bool {
	a, b := q[i], q[j]
	if a.steps+a.remaining != b.steps+b.remaining {
		return a.steps+a.remaining < b.steps+b.remaining
	}
	return a.remaining < b.remaining
}
func (q broadcastQueue) Swap(i, j int) { q[i], q[j] = q[j], q[i] }
func (q *broadcastQueue) Push(x any)   { *q = append(*q, x.(broadcastState)) }
func (q *broadcastQueue) Pop() any {
	old := *q
	x := old[len(old)-1]
	*q = old[:len(old)-1]
	return x
}
