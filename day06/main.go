package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

type Input struct {
	colidx [][2]int
	values []string
	ops    []string
}

func ParseInput(lines []string) (Input, error) {
	input := Input{}

	for _, line := range lines {
		if strings.Contains(line, "*") || strings.Contains(line, "+") || strings.Contains(line, "/") || strings.Contains(line, "-") {
			for _, v := range strings.Split(strings.TrimSpace(line), " ") {
				if v != "" {
					input.ops = append(input.ops, v)
				}
			}
		} else {
			input.values = append(input.values, line)
		}
	}

	start := 0

	for i := range len(input.values[0]) {
		isSpace := true
		for _, row := range input.values {
			if row[i] != ' ' {
				isSpace = false
				break
			}
		}

		if isSpace {
			input.colidx = append(input.colidx, [2]int{start, i})
			start = i + 1
		}
	}
	input.colidx = append(input.colidx, [2]int{start, len(input.values[0])})

	if len(input.colidx) != len(input.ops) {
		return input, fmt.Errorf("mismatched columns and operations: %d vs %d", len(input.colidx), len(input.ops))
	}

	return input, nil
}

func extractColPartOne(matrix []string, col [2]int) []int {
	var result []int

	for _, row := range matrix {
		s := strings.TrimSpace(row[col[0]:col[1]])
		v, _ := strconv.Atoi(s)
		result = append(result, v)
	}

	return result
}

func toFunc(op string) func(int, int) int {
	switch op {
	case "+":
		return func(a, b int) int { return a + b }
	case "*":
		return func(a, b int) int { return a * b }
	case "/":
		return func(a, b int) int { return a / b }
	case "-":
		return func(a, b int) int { return a - b }
	default:
		return nil
	}
}

func apply(values []int, op string) int {
	result := values[0]

	f := toFunc(op)

	// fmt.Print("Applying ", op, " to ", values, "\n")
	for _, v := range values[1:] {
		result = f(result, v)
	}

	return result
}

func PartOneSolution(input Input) (int, error) {
	sum := 0

	for i, idx := range input.colidx {
		values := extractColPartOne(input.values, idx)
		sum += apply(values, input.ops[i])
	}

	return sum, nil
}

func extractColPartTwo(matrix []string, col [2]int) []int {
	var result []int

	width := col[1] - col[0]
	strs := make([]string, width)

	for offset := range width {
		idx := col[0] + offset
		for _, row := range matrix {
			strs[offset] += string(row[idx])
		}
	}

	for _, s := range strs {
		v, _ := strconv.Atoi(strings.TrimSpace(s))

		result = append(result, v)
	}

	return result
}

func PartTwoSolution(input Input) (int, error) {
	sum := 0

	for i, idx := range input.colidx {
		values := extractColPartTwo(input.values, idx)
		sum += apply(values, input.ops[i])
	}

	return sum, nil
}

func main() {
	infile := "input.txt"
	if len(os.Args) == 2 {
		infile = os.Args[1]
	}
	fd, err := os.Open(infile)
	if err != nil {
		panic(err)
	}

	scanner := bufio.NewScanner(fd)

	lines := []string{}
	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}
	if err := scanner.Err(); err != nil {
		panic(err)
	}

	timeStart := time.Now()
	input, err := ParseInput(lines)
	if err != nil {
		panic(err)
	}
	fmt.Printf("Build input (%.2fms)\n", float64(time.Since(timeStart).Microseconds())/1000)

	timeStart = time.Now()
	values, err := PartOneSolution(input)
	if err != nil {
		panic(err)
	}
	fmt.Printf("Part 1 (%.2fms): %v\n", float64(time.Since(timeStart).Microseconds())/1000, values)

	timeStart = time.Now()
	values2, err := PartTwoSolution(input)
	if err != nil {
		panic(err)
	}
	fmt.Printf("Part 2 (%.2fms): %v\n", float64(time.Since(timeStart).Microseconds())/1000, values2)
}
