package main

import (
	"bufio"
	"fmt"
	"maps"
	"os"
	"time"
)

type Pos struct {
	x, y int
}

type Input struct {
	size Pos
	grid map[Pos]struct{}
}

var directions = []Pos{
	{-1, -1}, {0, -1}, {1, -1},
	{-1, 0}, {1, 0},
	{-1, 1}, {0, 1}, {1, 1},
}

func ParseInput(lines []string) (Input, error) {
	input := Input{
		size: Pos{
			x: len(lines[0]),
			y: len(lines),
		},
		grid: map[Pos]struct{}{},
	}

	for y, line := range lines {
		for x, ch := range line {
			if ch == '@' {
				p := Pos{x: x, y: y}
				input.grid[p] = struct{}{}
			}
		}
	}

	return input, nil
}

func countNeighbors(grid map[Pos]struct{}, p Pos) int {
	count := 0

	for _, d := range directions {
		np := Pos{x: p.x + d.x, y: p.y + d.y}
		if _, ok := grid[np]; ok {
			count++
		}
	}

	return count
}

func PartOneSolution(input Input) (int, error) {
	sum := 0

	for y := range input.size.y {
		for x := range input.size.x {
			p := Pos{x: x, y: y}

			if _, ok := input.grid[p]; !ok {
				continue
			}

			if countNeighbors(input.grid, p) < 4 {
				sum++
			}
		}
	}

	return sum, nil
}

func cleanNeighbors(size Pos, input map[Pos]struct{}) int {
	grid := maps.Clone(input)

	var removals []Pos
	for y := range size.y {
		for x := range size.x {
			p := Pos{x: x, y: y}

			if _, ok := grid[p]; !ok {
				continue
			}

			if countNeighbors(grid, p) < 4 {
				removals = append(removals, p)
			}
		}
	}

	if len(removals) == 0 {
		return 0
	}

	for _, p := range removals {
		delete(grid, p)
	}

	return len(removals) + cleanNeighbors(size, grid)
}

func PartTwoSolution(input Input) (int, error) {
	sum := cleanNeighbors(input.size, input.grid)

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
