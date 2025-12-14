package main

import (
	// "fmt"

	"regexp"
	"strings"

	// "strings"
	"testing"
)

var splitter = regexp.MustCompile("\r?\n")

var testData = strings.Trim(`
[.##.] (3) (1,3) (2) (2,3) (0,2) (0,1) {3,5,4,7}
[...#.] (0,2,3,4) (2,3) (0,4) (0,1,2) (1,2,3,4) {7,5,12,7,2}
[.###.#] (0,1,2,3,4) (0,3,4) (0,1,2,4,5) (1,2) {10,11,11,5,10,5}
`, "\n")

// var testData2 = strings.Trim(`
// [..####.#..] (1,4) (2,3,4,5,7) (5,7) (8,9) (0,2,3,4,6,9) (0,5,6) (0,1,2,3,8,9) (0,1,5,6) (0,1,3,4,5,6,7,8,9) (1,2,3,7,9) (0,1,6) (4,6) {250,76,34,45,38,224,231,34,51,61}
// `, "\n")

var testData2 = strings.Trim(`
[.#.#.##...] (1,2,3,4,5,6,8,9) (0,1,4,7,8,9) (1,4,5,6,7,8,9) (0,2,4,5,6,8) (0,2,3,7,8,9) (1,2,4,5,7,9) (2,3,7,9) (0,1,3,5,6,7,8) (0,1,4,7) {26,42,48,37,43,29,19,53,38,60}
`, "\n")

func TestPartOneA(t *testing.T) {
	lines := splitter.Split(testData, -1)
	input, err := ParseInput(lines)
	if err != nil {
		t.Errorf("Got error: %v", err)
		return
	}
	value, err := PartOneSolution(input)

	if err != nil {
		t.Errorf("Got error: %v", err)
		return
	}
	expect := 7
	if value != expect {
		t.Errorf("Expected %d got %d", expect, value)
	}
}

func TestPartTwoA(t *testing.T) {
	lines := splitter.Split(testData2, -1)
	input, err := ParseInput(lines)
	if err != nil {
		t.Errorf("Got error: %v", err)
		return
	}
	value, err := PartTwoSolution(input)

	if err != nil {
		t.Errorf("Got error: %v", err)
		return
	}
	expect := 33
	if value != expect {
		t.Errorf("Expected %d got %d", expect, value)
	}
}
