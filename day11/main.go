package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"time"
)

type Input struct {
	starts      []string
	connections map[string][]string
}

func ParseInput(lines []string) (Input, error) {
	input := Input{
		connections: make(map[string][]string),
	}

	for _, line := range lines {
		parts := strings.Split(line, " ")

		input.connections[strings.TrimSuffix(parts[0], ":")] = parts[1:]
	}

	return input, nil
}

func solveOne(key string, connections map[string][]string, seen map[string]bool) int {
	conns := connections[key]
	if len(conns) == 1 && conns[0] == "out" {
		return 1
	}

	count := 0
	for _, conn := range conns {
		seen[conn] = true
		count += solveOne(conn, connections, seen)
	}

	return count
}

func PartOneSolution(input Input) (int, error) {
	sum := 0

	for _, start := range input.connections["you"] {
		seen := make(map[string]bool)
		sum += solveOne(start, input.connections, seen)
	}

	return sum, nil
}

type cache struct {
	key      string
	fft, dac bool
}

func solveTwo(key string, connections map[string][]string, fft, dac bool, seen map[cache]int) int {
	conns := connections[key]
	if len(conns) == 1 && conns[0] == "out" {
		if fft && dac {
			return 1
		}

		return 0
	}

	count := 0
	for _, conn := range connections[key] {
		nfft, ndac := fft, dac
		if conn == "fft" {
			nfft = true
		}
		if conn == "dac" {
			ndac = true
		}

		k := cache{key: conn, fft: nfft, dac: ndac}
		if val, ok := seen[k]; ok {
			count += val
			continue
		}

		val := solveTwo(conn, connections, nfft, ndac, seen)
		seen[k] = val

		count += val
	}

	return count
}

func PartTwoSolution(input Input) (int, error) {
	sum := 0

	seen := map[cache]int{}
	for _, start := range input.connections["svr"] {
		sum += solveTwo(start, input.connections, false, false, seen)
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
