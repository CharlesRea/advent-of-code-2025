package main

import (
	_ "embed"
	"github.com/charlesrea/advent-of-code-2025/utils"
)

//go:embed input.txt
var inputContents string

//go:embed example.txt
var exampleContents string

func main() {
	utils.Runner(part1, part2, inputContents, exampleContents)
}

func part1(input string) int64 {
	return 0
}

func part2(input string) int64 {
	return 0
}
