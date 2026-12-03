// https://adventofcode.com/2026/day/2
package main

import (
	"slices"

	"github.com/dfryer1193/AoC-2026/internal/runner"
)

var distances = map[rune]int{
	'r': 0,
	'o': 1,
	'y': 2,
	'g': 3,
	'b': 4,
	'v': 5,
}

func main() {
	runner.Main(part1, part2)
}

func part1(input string) any {
	distance := 0
	currentPos := 0
	for _, c := range input {
		nextPos := distances[c]
		if nextPos > currentPos {
			distance += nextPos - currentPos
			currentPos = nextPos
			continue
		}

		moveDistance := 6 - (currentPos - nextPos)
		distance += moveDistance
		currentPos = nextPos
	}

	return distance
}

func part2(input string) any {
	found := []rune{'r', 'o', 'y', 'g', 'b', 'v'}
	for _, c := range input {
		if len(found) == 0 {
			break
		}

		if slices.Contains(found, c) {
			found = slices.DeleteFunc(found, func(cur rune) bool {
				return cur == c
			})
		}
	}

	return 6*len(input) - (6 - len(found))
}
