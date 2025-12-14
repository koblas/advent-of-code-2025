package main

import (
	"bufio"
	"fmt"
	"math"
	"os"
	"strconv"
	"strings"
	"time"
)

type Row struct {
	size    int
	goal    int
	buttons []int

	buttonInt [][]int
	joltage   []int
}

type Input struct {
	lines []Row
}

func ParseInput(lines []string) (Input, error) {
	input := Input{}

	for _, line := range lines {
		parts := strings.Split(line, " ")
		if len(parts) < 3 {
			return input, fmt.Errorf("invalid line: %s", line)
		}

		size := len(parts[0]) - 2
		row := Row{
			size: size,
		}
		for i, ch := range strings.Trim(parts[0], "[]") {
			if ch == '#' {
				row.goal |= 1 << (size - i - 1)
			}
		}

		for _, item := range parts[1 : len(parts)-1] {
			item = strings.Trim(item, "()")
			button := 0
			var val []int

			for _, ch := range strings.Split(item, ",") {
				if ch == "" {
					continue
				}
				v, err := strconv.Atoi(ch)
				if err != nil {
					return input, err
				}
				button |= 1 << (size - v - 1)

				val = append(val, v)
			}

			row.buttonInt = append(row.buttonInt, val)
			row.buttons = append(row.buttons, button)
		}

		for _, s := range strings.Split(strings.Trim(parts[len(parts)-1], "{}"), ",") {
			v, err := strconv.Atoi(s)
			if err != nil {
				return input, err
			}
			row.joltage = append(row.joltage, v)
		}

		input.lines = append(input.lines, row)
	}

	return input, nil
}

func solveOne(row Row) int {
	depth := 0
	states := []int{0}

	// fmt.Printf("Buttons: ")
	// for _, item := range row.buttons {
	// 	fmt.Printf("%0*b ", row.size, item)
	// }
	// fmt.Printf("\n")

	for {
		newStates := []int{}

		// fmt.Printf("Depth %d Goal: %0*b States: ", depth, row.size, row.goal)
		// for _, item := range states {
		// 	fmt.Printf("%0*b ", row.size, item)
		// }
		// fmt.Printf("\n")

		for _, item := range states {
			if item == row.goal {
				return depth
			}

			for _, button := range row.buttons {
				newStates = append(newStates, item^button)
			}
		}

		states = newStates
		depth += 1
	}
}

func PartOneSolution(input Input) (int, error) {
	sum := 0

	for _, row := range input.lines {
		sum += solveOne(row)
	}

	return sum, nil
}

func abs(a float64) float64 {
	if a < 0 {
		return -a
	}

	return a
}

type Matrix struct {
	rows, cols   int
	data         [][]float64
	dependents   []int
	independents []int
}

func matrixFromRow(row Row) *Matrix {
	rows := len(row.joltage)
	cols := len(row.buttons)
	m := &Matrix{
		rows: rows,
		cols: cols,
		data: make([][]float64, rows),
	}

	for i := range rows {
		m.data[i] = make([]float64, m.cols+1)
	}

	// bcopy := append([][]int{}, row.buttonInt...)
	// slices.SortFunc(bcopy, func(a []int, b []int) int {
	// 	return len(a) - len(b)
	// })

	for c, button := range row.buttonInt {
		for _, r := range button {
			m.data[r][c] = 1
		}
	}

	for r, jolt := range row.joltage {
		m.data[r][cols] = float64(jolt)
	}

	return m
}

func (m *Matrix) Print() {
	for r := 0; r < m.rows; r++ {
		for c := 0; c < m.cols; c++ {
			fmt.Printf("%4.1f ", m.data[r][c])
		}
		fmt.Printf("| %5.1f\n", m.data[r][m.cols])
	}
	fmt.Println()
}

const epsilon = 1e-6

func (m *Matrix) gaussEliminate() {
	pivot := 0
	col := 0

	for pivot < m.rows && col < m.cols {
		// Find best pivot row
		bestRow := pivot
		bestValue := abs(m.data[pivot][col])

		for r := pivot; r < m.rows; r++ {
			val := abs(m.data[r][col])
			if val > bestValue {
				bestRow = r
				bestValue = val
			}
		}

		// fmt.Println("Pivot col:", col, " best row:", bestRow, " value:", bestValue)

		// If best value is zero, this is a free variable
		if bestValue < epsilon {
			m.independents = append(m.independents, col)
			col++
			continue
		}

		// Swap rows and mark as dependent
		if pivot != bestRow {
			m.data[pivot], m.data[bestRow] = m.data[bestRow], m.data[pivot]
		}
		m.dependents = append(m.dependents, col)

		// Normalize pivot row
		pivotValue := m.data[pivot][col]
		for i := col; i <= m.cols; i++ {
			m.data[pivot][i] /= pivotValue
		}

		// Eliminate column in other rows
		for r := range m.rows {
			if r != pivot {
				factor := m.data[r][col]
				if abs(factor) > epsilon {
					for c := range m.cols + 1 {
						m.data[r][c] -= factor * m.data[pivot][c]
					}
				}
			}
		}

		pivot++
		col++

		// fmt.Println("After processing")
		// m.Print()
	}

	// Remaining columns are free variables
	for c := col; c < m.cols; c++ {
		m.independents = append(m.independents, c)
	}
}

func (m *Matrix) valid(values []int) (int, bool) {
	total := 0
	for _, v := range values {
		total += v
	}

	// Calculate dependent variable values
	for row := range len(m.dependents) {
		val := m.data[row][m.cols]

		for i, col := range m.independents {
			val -= m.data[row][col] * float64(values[i])
		}

		if val < -epsilon {
			return 0, false
		}

		rounded := math.Round(val)
		if abs(val-rounded) > epsilon {
			return 0, false
		}

		total += int(rounded)
	}

	// fmt.Println("Valid with total:", total)

	return total, true
}

func dfs(matrix *Matrix, idx int, values []int, minValue int, maxValue int) (int, bool) {
	if idx == len(matrix.independents) {
		if total, ok := matrix.valid(values); ok {
			if total < minValue {
				return total, true
			}
		}
		return 0, false
	}

	total := 0
	for i := range idx {
		total += values[i]
	}

	foundOnce := false
	for val := range maxValue {
		if total+val >= minValue {
			break
		}
		values[idx] = val
		if v, found := dfs(matrix, idx+1, values, minValue, maxValue); found {
			foundOnce = true
			minValue = min(v, minValue)
		}
	}

	return minValue, foundOnce
}

func solveTwo(row Row) int {
	m := matrixFromRow(row)

	// fmt.Println("Initial Matrix:")
	// m.Print()

	m.gaussEliminate()

	// fmt.Println("After Gauss:")
	// m.Print()

	maxVal := 0
	for _, jolts := range row.joltage {
		maxVal = max(maxVal, jolts+1)
	}

	values := make([]int, len(m.independents))

	minValue, found := dfs(m, 0, values, math.MaxInt, maxVal)
	if !found {
		// fmt.Println("No solution found")
		return 0
	}

	// fmt.Println("Min Value:", minValue)

	return minValue
}

func PartTwoSolution(input Input) (int, error) {
	sum := 0

	for _, row := range input.lines {
		sum += solveTwo(row)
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
