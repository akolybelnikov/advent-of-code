package main

import (
	"fmt"
	"math/big"
	"os"
	"strconv"
	"strings"

	"github.com/akolybelnikov/advent-of-code/2026/go/internal/utils"
)

type node struct {
	name         string
	coordinates  [2]int
	instructions instructions
}

type instructions struct {
	node1 string
	node2 string
	op    operation
}

type operation string

const (
	from    operation = "from"
	between operation = "between"
)

const SHOVEL = "SHOVEL"

func main() {
	data, err := os.ReadFile("inputs/day07.txt")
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
	nodes := make(map[string]*node, 0)
	queue := make(chan *node, len(lines))
	for _, line := range lines {
		node, err := newNode(line)
		if err != nil {
			fmt.Println(err)
			return 0
		}
		queue <- node
	}

	for len(queue) > 0 && nodes[SHOVEL] == nil {
		item := <-queue
		if !isProcessed(item, nodes) {
			queue <- item
		}
	}

	fmt.Println(nodes[SHOVEL])

	return 0
}

type equation struct {
	coeff map[string]*big.Rat
	rhs   [2]*big.Rat
}

func newEquation() *equation {
	return &equation{
		coeff: make(map[string]*big.Rat),
		rhs: [2]*big.Rat{
			new(big.Rat),
			new(big.Rat),
		},
	}
}

func (e *equation) add(name string, value *big.Rat) {
	if e.coeff[name] == nil {
		e.coeff[name] = new(big.Rat)
	}

	e.coeff[name].Add(e.coeff[name], value)

	if e.coeff[name].Sign() == 0 {
		delete(e.coeff, name)
	}
}

func (e *equation) pivot() string {
	p := ""

	for name := range e.coeff {
		if p == "" || name < p {
			p = name
		}
	}

	return p
}

// part two
func part2(input string) string {
	lines, err := utils.ParseLines(input)
	if err != nil {
		fmt.Println(err)
		return ""
	}

	items := make([]*node, 0, len(lines))

	for _, line := range lines {
		n, err := newNode(line)
		if err != nil {
			fmt.Println(err)
			return ""
		}

		items = append(items, n)
	}

	coordinates, err := process(items, "X")
	if err != nil {
		fmt.Println(err)
		return ""
	}

	return fmt.Sprintf("%d,%d",
		coordinates[0],
		coordinates[1],
	)
}

func newNode(line string) (*node, error) {
	var node node
	parts := strings.Split(line, " is ")
	node.name = strings.TrimSpace(parts[0])

	switch {
	case strings.HasPrefix(parts[1], "between"):
		split := strings.Fields(parts[1])
		node.instructions = instructions{
			node1: split[1],
			node2: split[3],
			op:    between,
		}
	case strings.HasPrefix(parts[1], "at"):
		instr := strings.Fields(parts[1])
		coord := strings.Split(instr[1], ",")
		x, err := strconv.Atoi(coord[0])
		if err != nil {
			return nil, err
		}
		y, err := strconv.Atoi(coord[1])
		if err != nil {
			return nil, err
		}
		node.coordinates = [2]int{x, y}
	default:
		split := strings.Fields(parts[1])
		coord := strings.Split(split[0], ",")
		x, err := strconv.Atoi(coord[0])
		if err != nil {
			return nil, err
		}
		y, err := strconv.Atoi(coord[1])
		if err != nil {
			return nil, err
		}
		node.coordinates = [2]int{x, y}
		node.instructions = instructions{
			node1: split[2],
			op:    from,
		}
	}

	return &node, nil
}

func isProcessed(node *node, nodes map[string]*node) bool {
	switch node.instructions.op {
	case between:
		node1 := nodes[node.instructions.node1]
		node2 := nodes[node.instructions.node2]
		if node1 == nil || node2 == nil {
			return false
		}
		node.coordinates[0] = (node1.coordinates[0] + node2.coordinates[0]) / 2
		node.coordinates[1] = (node1.coordinates[1] + node2.coordinates[1]) / 2
		nodes[node.name] = node
	case from:
		node1 := nodes[node.instructions.node1]
		if node1 == nil {
			return false
		}
		node.coordinates[0] = node1.coordinates[0] + node.coordinates[0]
		node.coordinates[1] = node1.coordinates[1] + node.coordinates[1]
		nodes[node.name] = node
	default:
		nodes[node.name] = node
	}

	return true
}

func process(items []*node, target string) ([2]int, error) {
	var result [2]int

	rows := make(map[string]*equation)

	for _, n := range items {
		e := newEquation()

		// Convert instruction into an equation.
		switch n.instructions.op {
		case between:
			e.add(n.name, big.NewRat(2, 1))
			e.add(n.instructions.node1, big.NewRat(-1, 1))
			e.add(n.instructions.node2, big.NewRat(-1, 1))

		case from:
			e.add(n.name, big.NewRat(1, 1))
			e.add(n.instructions.node1, big.NewRat(-1, 1))

			for i, v := range n.coordinates {
				e.rhs[i].SetInt64(int64(v))
			}

		default:
			e.add(n.name, big.NewRat(1, 1))

			for i, v := range n.coordinates {
				e.rhs[i].SetInt64(int64(v))
			}
		}

		// Gaussian elimination.
		for len(e.coeff) > 0 {
			p := e.pivot()
			factor := new(big.Rat).Set(e.coeff[p])

			old, exists := rows[p]

			if !exists {
				// Normalize the pivot coefficient to 1.
				for _, c := range e.coeff {
					c.Quo(c, factor)
				}

				for _, v := range e.rhs {
					v.Quo(v, factor)
				}

				rows[p] = e
				break
			}

			// Eliminate the shared variable.
			for name, c := range old.coeff {
				delta := new(big.Rat).Mul(factor, c)
				e.add(name, delta.Neg(delta))
			}

			for i, v := range old.rhs {
				delta := new(big.Rat).Mul(factor, v)
				e.rhs[i].Sub(e.rhs[i], delta)
			}
		}

		if len(e.coeff) == 0 &&
			(e.rhs[0].Sign() != 0 || e.rhs[1].Sign() != 0) {
			return result, fmt.Errorf("inconsistent equations")
		}
	}

	// Resolve only the requested target.
	e := newEquation()
	e.add(target, big.NewRat(1, 1))

	for len(e.coeff) > 0 {
		p := e.pivot()

		old, ok := rows[p]
		if !ok {
			return result, fmt.Errorf(
				"%s is not uniquely determined", target,
			)
		}

		factor := new(big.Rat).Set(e.coeff[p])

		for name, c := range old.coeff {
			delta := new(big.Rat).Mul(factor, c)
			e.add(name, delta.Neg(delta))
		}

		for i, v := range old.rhs {
			delta := new(big.Rat).Mul(factor, v)
			e.rhs[i].Add(e.rhs[i], delta)
		}
	}

	// Convert exact rational coordinates into integers.
	for i, v := range e.rhs {
		if !v.IsInt() || !v.Num().IsInt64() {
			return result, fmt.Errorf("invalid coordinate: %s", v)
		}

		x := v.Num().Int64()
		result[i] = int(x)

		if int64(result[i]) != x {
			return result, fmt.Errorf("coordinate overflows int")
		}
	}

	return result, nil
}
