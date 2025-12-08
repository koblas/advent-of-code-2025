package main

import (
	"bufio"
	"fmt"
	"os"
	"time"
)

type Pos struct {
	x, y int
}

type Input struct {
	grid  map[Pos]rune
	start Pos
}

func ParseInput(lines []string) (Input, error) {
	input := Input{
		grid: map[Pos]rune{},
	}

	for y, line := range lines {
		for x, ch := range line {
			p := Pos{x: x, y: y}
			input.grid[p] = ch

			if ch == 'S' {
				input.start = p
			}
		}
	}

	return input, nil
}

func step(beams map[Pos]int, grid map[Pos]rune) (map[Pos]int, int) {
	newBeams := map[Pos]int{}
	splits := 0

	for b, cnt := range beams {
		p := Pos{x: b.x, y: b.y + 1}
		if grid[p] == '^' {
			newBeams[Pos{x: p.x - 1, y: p.y}] += cnt
			newBeams[Pos{x: p.x + 1, y: p.y}] += cnt

			splits += 1
		} else {
			newBeams[p] += cnt
		}
	}

	return newBeams, splits
}

func simulate(input Input) (int, int) {
	beams := map[Pos]int{}
	beams[input.start] = 1

	totalSplits := 0
	for {
		done := false
		for p := range beams {
			if _, ok := input.grid[p]; !ok {
				done = true
				break
			}
		}
		if done {
			totalPaths := 0
			for _, cnt := range beams {
				totalPaths += cnt
			}

			return totalSplits, totalPaths
		}

		var count int
		beams, count = step(beams, input.grid)

		totalSplits += count
	}
}

func PartOneSolution(input Input) (int, error) {
	sum := 0

	sum, _ = simulate(input)

	return sum, nil
}

func PartTwoSolution(input Input) (int, error) {
	sum := 0

	_, sum = simulate(input)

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
