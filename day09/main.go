package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

type Pos struct {
	x, y int
}

type Input struct {
	points []Pos
}

func ParseInput(lines []string) (Input, error) {
	input := Input{}

	for y, line := range lines {
		if line == "" {
			continue
		}

		parts := strings.Split(line, ",")
		if len(parts) != 2 {
			return input, fmt.Errorf("line %d: expected 2 parts got %d", y+1, len(parts))
		}
		x, err := strconv.Atoi(parts[0])
		if err != nil {
			return input, fmt.Errorf("line %d: parsing low range: %w", y+1, err)
		}
		y, err := strconv.Atoi(parts[1])
		if err != nil {
			return input, fmt.Errorf("line %d: parsing high range: %w", y+1, err)
		}

		input.points = append(input.points, Pos{x: x, y: y})
	}

	return input, nil
}

func abs(a int) int {
	if a < 0 {
		return -a
	}

	return a
}

func area(a, b Pos) int {
	dx := abs(a.x-b.x) + 1
	dy := abs(a.y-b.y) + 1

	return dx * dy
}

func minMax(a, b int) (int, int) {
	if a < b {
		return a, b
	}

	return b, a
}

func solveOne(points []Pos) int {
	maxArea := 0

	for i, a := range points[0 : len(points)-1] {
		for _, b := range points[i+1:] {
			// fmt.Println("Considering:", a, b, "dx:", dx, "dy:", dy, "area:", dx*dy)

			maxArea = max(area(a, b), maxArea)
		}
	}

	return maxArea
}

func PartOneSolution(input Input) (int, error) {
	sum := solveOne(input.points)

	return sum, nil
}

func solveTwo(points []Pos) int {
	edges := make([][2]Pos, 0, len(points))
	prev := points[len(points)-1]
	for _, p := range points {
		edges = append(edges, [2]Pos{prev, p})
		prev = p
	}

	var intersect = func(a, b Pos) bool {
		minX, maxX := minMax(a.x, b.x)
		minY, maxY := minMax(a.y, b.y)
		for _, inter := range edges {
			iMinX, iMaxX := minMax(inter[0].x, inter[1].x)
			iMinY, iMaxY := minMax(inter[0].y, inter[1].y)
			if minX < iMaxX && maxX > iMinX && minY < iMaxY && maxY > iMinY {
				return true
			}
		}
		return false
	}

	maxArea := 0

	for i, a := range points[0 : len(points)-1] {
		for _, b := range points[i+1:] {
			if !intersect(a, b) {
				maxArea = max(area(a, b), maxArea)
			}
		}
	}

	return maxArea
}

func PartTwoSolution(input Input) (int, error) {
	sum := solveTwo(input.points)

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
