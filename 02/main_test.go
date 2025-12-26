package main

import "testing"
import "github.com/charlesrea/advent-of-code-2025/utils"

func TestPart1(t *testing.T) {
	testCases := []utils.TestCase{
		{Name: "example", Input: exampleContents, Result: 1227775554},
		{Name: "actual", Input: inputContents, Result: 0},
	}
	utils.Test(t, testCases, part1)
}

func TestPart2(t *testing.T) {
	testCases := []utils.TestCase{
		{Name: "example", Input: exampleContents, Result: 0},
		{Name: "actual", Input: inputContents, Result: 0},
	}
	utils.Test(t, testCases, part2)
}
