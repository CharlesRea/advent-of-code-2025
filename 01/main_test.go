package main

import "testing"
import "github.com/charlesrea/advent-of-code-2025/utils"

func TestPart1(t *testing.T) {
	testCases := []utils.TestCase{
		{Name: "example", Input: exampleContents, Result: 3},
		{Name: "actual", Input: inputContents, Result: 1074},
	}
	utils.Test(t, testCases, part1)
}

func TestPart2(t *testing.T) {
	testCases := []utils.TestCase{
		{Name: "example", Input: exampleContents, Result: 6},
		{Name: "actual", Input: inputContents, Result: 6497},
		{Input: "R50", Result: 1},
		{Input: "L50", Result: 1},
		{Input: "L150", Result: 2},
		{Input: "R150", Result: 2},
		{Input: "R49", Result: 0},
		{Input: "L49", Result: 0},
		{Input: "R50\nR100", Result: 2},
		{Input: "R1000", Result: 10},
	}
	utils.Test(t, testCases, part2)
}
