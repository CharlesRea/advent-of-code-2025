package utils

import (
	"flag"
	"fmt"
)

type Solver func(input string) int64

func Runner(part1 Solver, part2 Solver, inputContents string, exampleContents string) {
	part := flag.Int("part", 1, "Part 1 or 2")
	useExample := flag.Bool("example", false, "Use example as input")
	flag.Parse()

	var input string

	if *useExample {
		input = exampleContents
	} else {
		input = inputContents
	}

	if result, err := solve(*part, input, part1, part2); err != nil {
		fmt.Printf("Error running solution: %v\n", err)
	} else {
		fmt.Println("Solution:", result)
	}
}

func solve(part int, input string, part1 Solver, part2 Solver) (int64, error) {
	switch part {
	case 1:
		return part1(input), nil
	case 2:
		return part2(input), nil
	default:
		return 0, fmt.Errorf("invalid part")
	}
}
