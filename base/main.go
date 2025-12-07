package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

type Range struct {
	low, high int
}

type Input struct {
	ranges []*Range
	items  []int
}

func ParseInput(lines []string) (Input, error) {
	input := Input{}

	for y, line := range lines {
		if line == "" {
			continue
		}

		parts := strings.Split(line, "-")
		if len(parts) == 2 {
			l, err := strconv.Atoi(parts[0])
			if err != nil {
				return input, fmt.Errorf("line %d: parsing low range: %w", y+1, err)
			}
			h, err := strconv.Atoi(parts[1])
			if err != nil {
				return input, fmt.Errorf("line %d: parsing high range: %w", y+1, err)
			}

			input.ranges = append(input.ranges, &Range{low: l, high: h})
		} else {
			v, err := strconv.Atoi(line)
			if err != nil {
				return input, fmt.Errorf("line %d: parsing item: %w", y+1, err)
			}
			input.items = append(input.items, v)
		}
	}

	return input, nil
}

func contained(ranges []*Range, item int) bool {
	for _, r := range ranges {
		if item >= r.low && item <= r.high {
			return true
		}
	}
	return false
}

func PartOneSolution(input Input) (int, error) {
	sum := 0

	for _, item := range input.items {
		if contained(input.ranges, item) {
			sum += 1
		}
	}

	return sum, nil
}

func PartTwoSolution(input Input) (int, error) {
	sum := 0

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
