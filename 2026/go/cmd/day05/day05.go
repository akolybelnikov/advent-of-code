package main

import (
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"
)

type op string

const (
	div  op = "div"
	mul  op = "mul"
	set  op = "set"
	bksp op = "bksp"
	oct  op = "oct"
	repl op = "repl"
)

type button struct {
	op     op
	factor int
	old    int
	new    int
}

func (b button) apply(cur int) int {
	switch b.op {
	case div:
		return divide(cur, b)
	case mul:
		return multiply(cur, b)
	case set:
		return setNew(cur, b)
	case bksp:
		return backspace(cur)
	case oct:
		return toOctal(cur)
	case repl:
		return replace(cur, b)
	default:
		return cur
	}
}

type instruction [3]button

func main() {
	data, err := os.ReadFile("inputs/day05.txt")
	if err != nil {
		fmt.Println("Failed to read input file.", err)
		os.Exit(0)
	}
	input := string(data)
	input = strings.Trim(input, " \n\t\r ")

	fmt.Println("--- Part One ---")
	fmt.Println("Result:", part1(input))

	fmt.Println("--- Part Two ---")
	fmt.Println("Result:", part2(input))

	os.Exit(0)
}

// part one
func part1(input string) int {
	buttons, err := parseButtons(input)
	if err != nil {
		fmt.Println(err)
		return 0
	}
	instructions := getButtonCombinations(buttons)
	results := make(map[int]struct{})
	for _, instruction := range instructions {
		cur := 0
		for _, btn := range instruction {
			if btn.op == "" {
				break
			}
			cur = btn.apply(cur)
		}
		if cur != 0 {
			results[cur] = struct{}{}
		}
	}
	var res int
	for num := range results {
		res += num
	}
	return res
}

// part two
func part2(input string) int {
	buttons, err := parseButtons(input)
	if err != nil {
		fmt.Println(err)
		return 0
	}

	var visited [10000]bool
	visited[0] = true

	queue := []int{0}
	sum := 0

	for head := 0; head < len(queue); head++ {
		current := queue[head]

		for _, btn := range buttons {
			next := btn.apply(current)

			// A button that exceeds four digits does nothing.
			// current is already visited, so skip this press.
			if next > 9999 {
				continue
			}

			// Another sequence may have already reached this number.
			if visited[next] {
				continue
			}

			// Record the discovery and examine its buttons later.
			visited[next] = true
			queue = append(queue, next)
			sum += next
		}
	}

	return sum
}

func parseButtons(input string) ([]button, error) {
	parsed := strings.Split(input, " ")
	buttons := make([]button, 0, len(parsed))
	for _, btn := range parsed {
		btn = strings.Trim(btn, "[]")
		switch {
		case btn == "bksp":
			buttons = append(buttons, button{op: bksp})
		case btn == "oct":
			buttons = append(buttons, button{op: oct})
		case strings.HasPrefix(btn, "/"):
			btn = strings.Trim(btn, "/")
			factor, err := strconv.Atoi(btn)
			if err != nil {
				return nil, err
			}
			buttons = append(buttons, button{op: div, factor: factor})
		case strings.HasPrefix(btn, "*"):
			btn = strings.Trim(btn, "*")
			factor, err := strconv.Atoi(btn)
			if err != nil {
				return nil, err
			}
			buttons = append(buttons, button{op: mul, factor: factor})
		case strings.Contains(btn, "-"):
			parts := strings.Split(btn, "-")
			old, err := strconv.Atoi(parts[0])
			if err != nil {
				return nil, err
			}
			newPart := strings.Trim(parts[1], ">")
			new, err := strconv.Atoi(newPart)
			if err != nil {
				return nil, err
			}
			buttons = append(buttons, button{op: repl, old: old, new: new})
		default:
			num, err := strconv.Atoi(btn)
			if err != nil {
				return nil, err
			}
			buttons = append(buttons, button{op: set, new: num})
		}
	}

	return buttons, nil
}

func getButtonCombinations(buttons []button) []instruction {
	instructions := make([]instruction, 0)
	for _, btn := range buttons {
		addCombinations(instruction{btn}, 1, buttons, &instructions)
	}

	return instructions
}

func addCombinations(current instruction, length int, buttons []button, instructions *[]instruction) {
	// Record every prefix, so sequences of one, two, or three buttons are included.
	*instructions = append(*instructions, current)

	// Three buttons is the maximum instruction length.
	if length == len(current) {
		return
	}

	// Try every button next; repeated buttons and different orderings are valid.
	for _, btn := range buttons {
		// Copy the array so each branch keeps its own ordered button sequence.
		next := current
		next[length] = btn

		// Continue exploring this ordered sequence until it reaches the length limit.
		addCombinations(next, length+1, buttons, instructions)
	}
}

func divide(cur int, btn button) int {
	return cur / btn.factor
}

func multiply(cur int, btn button) int {
	return cur * btn.factor
}

func setNew(cur int, btn button) int {
	return cur*10 + btn.new
}

func backspace(cur int) int {
	digits := digits(cur)
	return fromDigits(digits[:len(digits)-1])
}

func toOctal(cur int) int {
	result := 0
	factor := 1

	for cur > 0 {
		result += (cur & 7) * factor
		cur >>= 3
		factor *= 10
	}

	return result
}

func replace(cur int, btn button) int {
	digits := digits(cur)
	newNum := make([]int, len(digits))
	for i, d := range digits {
		if d == btn.old {
			newNum[i] = btn.new
		} else {
			newNum[i] = d
		}

	}

	return fromDigits(newNum)
}

func digits(n int) []int {
	if n == 0 {
		return []int{0}
	}

	result := []int{}

	for n > 0 {
		result = append(result, n%10)
		n /= 10
	}

	slices.Reverse(result)
	return result
}

func fromDigits(digits []int) int {
	result := 0

	for _, digit := range digits {
		result = result*10 + digit
	}

	return result
}
