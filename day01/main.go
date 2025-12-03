package main

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"strconv"
	"time"
)

type Pair struct {
	dir   int
	count int
}

type Input struct {
	pairs []Pair
}

const maxValue = 100

func ParseInput(lines []string) (Input, error) {
	input := Input{}

	for _, line := range lines {
		val, err := strconv.Atoi(line[1:])
		if err != nil {
			return input, errors.New("invalid number in line: " + line)
		}
		dir := 1
		if line[0] == 'L' {
			dir = -1
		}
		p := Pair{
			dir:   dir,
			count: val,
		}

		input.pairs = append(input.pairs, p)
	}

	return input, nil
}

func PartOneSolution(input Input) (int, error) {
	sum := 0
	pos := 50

	for _, p := range input.pairs {
		pos += p.dir * p.count
		if pos < 0 {
			pos += maxValue
		} else if pos >= maxValue {
			pos -= maxValue
		}

		if pos == 0 {
			sum++
		}
	}

	return sum, nil
}

func PartTwoSolution(input Input) (int, error) {
	sum := 0
	pos := 50

	for _, p := range input.pairs {
		// fmt.Printf("%s%d at %d\n", p.dir, p.count, pos)
		for range p.count {
			pos += p.dir
			switch {
			case pos < 0:
				pos += maxValue
			case pos >= maxValue:
				pos -= maxValue
			}
			if pos == 0 {
				sum += 1
			}
		}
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
