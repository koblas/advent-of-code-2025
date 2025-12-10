package main

import (
	"bufio"
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"
	"time"
)

type Point struct {
	x, y, z int
}

type Input struct {
	points []Point
}

func ParseInput(lines []string) (Input, error) {
	input := Input{}

	for y, line := range lines {
		parts := strings.Split(line, ",")
		if len(parts) != 3 {
			return input, fmt.Errorf("invalid line %d: %s", y+1, line)
		}
		x, err := strconv.Atoi(parts[0])
		if err != nil {
			return input, fmt.Errorf("invalid x on line %d: %s", y+1, parts[0])
		}
		y, err := strconv.Atoi(parts[1])
		if err != nil {
			return input, fmt.Errorf("invalid y on line %d: %s", y+1, parts[1])
		}
		z, err := strconv.Atoi(parts[2])
		if err != nil {
			return input, fmt.Errorf("invalid z on line %d: %s", y+1, parts[2])
		}

		input.points = append(input.points, Point{x: x, y: y, z: z})
	}

	return input, nil
}

type edge struct {
	a, b Point
	dist int
}

func createEdges(points []Point) []edge {
	var edges []edge

	seen := map[[2]Point]struct{}{}
	for _, p := range points {
		seen[[2]Point{p, p}] = struct{}{}
		for _, val := range points {
			p2 := minPoint(p, val)
			if _, found := seen[p2]; found {
				continue
			}
			seen[p2] = struct{}{}

			dx := p.x - val.x
			dy := p.y - val.y
			dz := p.z - val.z
			d := dx*dx + dy*dy + dz*dz // Distance square

			edges = append(edges, edge{a: p, b: val, dist: d})
		}
	}

	slices.SortFunc(edges, func(a, b edge) int {
		return a.dist - b.dist
	})

	return edges
}

func minPoint(a, b Point) [2]Point {
	if a.x < b.x {
		return [2]Point{a, b}
	} else if a.x > b.x {
		return [2]Point{b, a}
	}

	if a.y < b.y {
		return [2]Point{a, b}
	} else if a.y > b.y {
		return [2]Point{b, a}
	}

	if a.z < b.z {
		return [2]Point{a, b}
	} else {
		return [2]Point{b, a}
	}
}

func solveOne(points []Point, size int) int {
	// Implement the logic for Part One here
	edges := createEdges(points)

	circuts := [][]Point{}
	used := map[Point]int{}
	count := 0

	for _, near := range edges {
		// fmt.Println("At count:", count)
		if count >= size {
			// if len(pairUsed) >= size {
			break
		}

		// fmt.Println("Processing near:", near.a, "near:", near.b)

		pUsed, pFound := used[near.a]
		nUsed, nFound := used[near.b]

		count += 1

		// fmt.Println("Considering:", near.point, "near:", near.near, "aFound:", aFound, "bFound:", bFound)

		switch {
		case !pFound && !nFound:
			// fmt.Println(" Creating new circut #", len(circuts))
			// New circut
			used[near.a] = len(circuts)
			used[near.b] = len(circuts)
			circuts = append(circuts, []Point{near.a, near.b})
		case pFound && !nFound:
			// fmt.Println(" Point already in circut, adding near", near.a, "to #", pUsed)
			// Add b to a's circut
			used[near.b] = pUsed
			circuts[pUsed] = append(circuts[pUsed], near.b)
		case !pFound && nFound:
			// fmt.Println(" Near point already in circut, adding point", near.a, "to #", nUsed)
			// Add a to b's circut
			used[near.a] = nUsed
			circuts[nUsed] = append(circuts[nUsed], near.a)
		case pFound && nFound:
			if pUsed != nUsed {
				// fmt.Println(" Merging circuts #", pUsed, " to #", nUsed)
				// fmt.Println("  Circuts before merge:", circuts[pUsed], circuts[nUsed])
				circuts[pUsed] = append(circuts[pUsed], circuts[nUsed]...)
				circuts[nUsed] = nil
				// fmt.Println("  Circuts after merge:", circuts[pUsed], circuts[nUsed])

				for p, cid := range used {
					if cid == nUsed {
						used[p] = pUsed
					}
				}
			} else {
				// fmt.Println(" Both points already in same circut #", pUsed)
			}
		}
	}

	slices.SortFunc(circuts, func(a, b []Point) int {
		return len(b) - len(a)
	})

	// for _, c := range circuts {
	// 	fmt.Printf("Circut: %v\n", c)
	// }

	return len(circuts[0]) * len(circuts[1]) * len(circuts[2])
}

func PartOneSolution(input Input, size int) (int, error) {
	sum := 0

	sum = solveOne(input.points, size)

	return sum, nil
}

func solveTwo(points []Point) int {
	// Implement the logic for Part One here
	edges := createEdges(points)

	circuts := [][]Point{}
	used := map[Point]int{}
	count := 0

	allPoints := map[Point]struct{}{}
	for _, p := range points {
		allPoints[p] = struct{}{}
	}

	for _, near := range edges {
		// fmt.Println("At count:", count)

		// fmt.Println("Processing near:", near.a, "near:", near.b)

		pUsed, pFound := used[near.a]
		nUsed, nFound := used[near.b]
		delete(allPoints, near.a)
		delete(allPoints, near.b)

		count += 1

		// fmt.Println("Considering:", near.point, "near:", near.near, "aFound:", aFound, "bFound:", bFound)

		switch {
		case !pFound && !nFound:
			// fmt.Println(" Creating new circut #", len(circuts))
			// New circut
			used[near.a] = len(circuts)
			used[near.b] = len(circuts)
			circuts = append(circuts, []Point{near.a, near.b})
		case pFound && !nFound:
			// fmt.Println(" Point already in circut, adding near", near.a, "to #", pUsed)
			// Add b to a's circut
			used[near.b] = pUsed
			circuts[pUsed] = append(circuts[pUsed], near.b)
		case !pFound && nFound:
			// fmt.Println(" Near point already in circut, adding point", near.a, "to #", nUsed)
			// Add a to b's circut
			used[near.a] = nUsed
			circuts[nUsed] = append(circuts[nUsed], near.a)
		case pFound && nFound:
			if pUsed != nUsed {
				// fmt.Println(" Merging circuts #", pUsed, " to #", nUsed)
				// fmt.Println("  Circuts before merge:", circuts[pUsed], circuts[nUsed])
				circuts[pUsed] = append(circuts[pUsed], circuts[nUsed]...)
				circuts[nUsed] = nil
				// fmt.Println("  Circuts after merge:", circuts[pUsed], circuts[nUsed])

				for p, cid := range used {
					if cid == nUsed {
						used[p] = pUsed
					}
				}
			} else {
				// fmt.Println(" Both points already in same circut #", pUsed)
			}
		}

		if len(allPoints) == 0 {
			return near.a.x * near.b.x
		}
	}

	return -1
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
	values, err := PartOneSolution(input, 1_000)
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
