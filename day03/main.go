package main

import (
	"bufio"
	"fmt"
	"os"
	"time"
)

type Pair struct {
	a, b int
}

type Input struct {
	banks [][]int
}

func ParseInput(lines []string) (Input, error) {
	input := Input{}

	for _, line := range lines {
		bank := make([]int, 0, len(line))
		for ch := range line {
			bank = append(bank, int(line[ch]-'0'))
		}
		input.banks = append(input.banks, bank)
	}

	return input, nil
}

func maxJoltage2(bank []int) int {
	a := 0
	b := 0

	for i, v := range bank {
		if v > a && i != len(bank)-1 {
			a = v
			b = 0
		} else if v > b {
			b = v
		}
	}

	// fmt.Println("Max joltage:", bank, a*10+b)

	return a*10 + b
}

func maxJoltageN(bank []int, digits int) int {
	jolts := make([]int, digits)

	for i, v := range bank {
		for j := range digits {
			if v > jolts[j] && i < len(bank)-digits+j+1 {
				jolts[j] = v
				for k := j + 1; k < digits; k++ {
					jolts[k] = 0
				}
				break
			}
		}
	}

	// fmt.Println("Max joltage:", bank, a*10+b)

	value := 0
	for _, v := range jolts {
		value = value*10 + v
	}
	return value
}

func PartOneSolution(input Input) (int, error) {
	sum := 0

	for _, bank := range input.banks {
		// value := maxJoltage2(bank)
		value := maxJoltageN(bank, 2)

		sum += value
	}

	return sum, nil
}

func PartTwoSolution(input Input) (int, error) {
	sum := 0

	for _, bank := range input.banks {
		// value := maxJoltage2(bank)
		value := maxJoltageN(bank, 12)

		sum += value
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
