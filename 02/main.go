package main

import (
	_ "embed"
	"github.com/charlesrea/advent-of-code-2025/utils"
	"strconv"
	"strings"
)

//go:embed input.txt
var inputContents string

//go:embed example.txt
var exampleContents string

type productRange struct {
	minId int
	maxId int
}

func (r productRange) invalidIds() []int {
	invalidIds := make([]int, 0)
	for i := r.minId; i <= r.maxId; i++ {
		if isInvalidId(i) {
			invalidIds = append(invalidIds, i)
		}
	}

	return invalidIds
}

func isInvalidId(id int) bool {
	idString := strconv.Itoa(id)
	length := len(idString)
	return length%2 == 0 && idString[0:length/2] == idString[length/2:]
}

func (r productRange) invalidIdsPart2() []int {
	invalidIds := make([]int, 0)
	for i := r.minId; i <= r.maxId; i++ {
		if isInvalidIdPart2(i) {
			invalidIds = append(invalidIds, i)
		}
	}

	return invalidIds
}

func isInvalidIdPart2(id int) bool {
	idString := strconv.Itoa(id)
	length := len(idString)

	for repeatingLength := 1; repeatingLength < length; repeatingLength++ {
		if length % repeatingLength != 0 {
			continue
		}
		substring := idString[0:repeatingLength]

		if idString == strings.Repeat(substring, length / repeatingLength) {
			println(idString)
			return true
		}
	}
	return false
}

func parseRange(input string) productRange {
	parts := strings.Split(input, "-")
	minId, err := strconv.Atoi(parts[0])
	if err != nil {
		panic(err)
	}
	maxId, err := strconv.Atoi(parts[1])
	if err != nil {
		panic(err)
	}

	return productRange{minId, maxId}
}

func parseRanges(input string) []productRange {
	parts := strings.Split(input, ",")
	ranges := make([]productRange, 0, len(parts))
	for _, part := range parts {
		ranges = append(ranges, parseRange(part))
	}
	return ranges
}

func main() {
	utils.Runner(part1, part2, inputContents, exampleContents)
}

func part1(input string) int64 {
	ranges := parseRanges(input)
	invalidIdSum := 0

	for _, productRange := range ranges {
		for _, invalidId := range productRange.invalidIds() {
			invalidIdSum += invalidId
		}
	}
	return int64(invalidIdSum)
}

func part2(input string) int64 {
	ranges := parseRanges(input)
	invalidIdSum := 0

	for _, productRange := range ranges {
		for _, invalidId := range productRange.invalidIdsPart2() {
			println(invalidId)
			invalidIdSum += invalidId
		}
	}
	return int64(invalidIdSum)
}
