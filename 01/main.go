package main

import (
	_ "embed"
	"fmt"
	"github.com/charlesrea/advent-of-code-2025/utils"
	"strconv"
	"strings"
)

//go:embed input.txt
var inputContents string

//go:embed example.txt
var exampleContents string

func main() {
	utils.Runner(part1, part2, inputContents, exampleContents)
}

type instruction struct {
	value int
}

func parseInstruction(input string) instruction {
	direction := input[0:1]
	value, err := strconv.Atoi(input[1:])
	if err != nil {
		panic(fmt.Errorf("could not parse input %s: %w", input, err))
	}

	switch direction {
	case "L":
		return instruction{-value}
	case "R":
		return instruction{value}
	default:
		panic(fmt.Errorf("unknown direction %q", direction))
	}
}

func parseInstructions(input string) []instruction {
	lines := strings.Split(input, "\n")

	instructions := make([]instruction, 0, len(lines))
	for _, line := range lines {
		instructions = append(instructions, parseInstruction(line))
	}

	return instructions
}

func part1(input string) int64 {
	location := 50
	password := 0

	instructions := parseInstructions(input)

	for _, instruction := range instructions {
		location = utils.Mod(location+instruction.value, 100)

		if location == 0 {
			password++
		}
	}
	return int64(password)
}

func part2(input string) int64 {
	location := 50
	password := 0

	instructions := parseInstructions(input)

	for _, instruction := range instructions {
		fullRotations := utils.Abs(instruction.value) / 100
		password += fullRotations

		remainder := instruction.value % 100
		newLocation := location + remainder

		if location != 0 && (newLocation <= 0 || newLocation >= 100) {
			password++
		}

		location = utils.Mod(location+instruction.value, 100)
	}
	return int64(password)
}
