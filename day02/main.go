package main

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

type Pair struct {
	a, b int
}

type Input struct {
	pairs []Pair
}

func ParseInput(lines []string) (Input, error) {
	input := Input{}

	for _, line := range lines {
		for _, r := range strings.Split(line, ",") {
			if r == "" {
				continue
			}
			pair := strings.Split(r, "-")
			if len(pair) != 2 {
				return Input{}, errors.New("invalid pair: " + r)
			}

			a, err := strconv.Atoi(pair[0])
			if err != nil {
				return Input{}, errors.New("invalid number in pair: " + r)
			}
			b, err := strconv.Atoi(pair[1])
			if err != nil {
				return Input{}, errors.New("invalid number in pair: " + r)
			}

			input.pairs = append(input.pairs, Pair{a: a, b: b})
		}
	}

	return input, nil
}

func oneRepeat(v int) bool {
	s := strconv.Itoa(v)
	if len(s)%2 != 0 {
		return false
	}
	mid := len(s) / 2

	return s[0:mid] == s[mid:]
}

func PartOneSolution(input Input) (int, error) {
	sum := 0

	for _, p := range input.pairs {
		for v := p.a; v <= p.b; v++ {
			if oneRepeat(v) {
				sum += v
			}
		}
	}

	return sum, nil
}

func twoRepeat(v int) bool {
	s := strconv.Itoa(v)

	for l := 1; l <= len(s)/2; l++ {
		if len(s)%l != 0 {
			continue
		}

		seek := s[0:l]

		found := true
		for p := 0; p < len(s); p += l {
			if s[p:p+l] != seek {
				found = false
				break
			}
		}

		if found {
			return true
		}
	}

	return false
}

func PartTwoSolution(input Input) (int, error) {
	sum := 0

	for _, p := range input.pairs {
		for v := p.a; v <= p.b; v++ {
			if twoRepeat(v) {
				sum += v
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
