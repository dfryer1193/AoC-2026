// https://adventofcode.com/2026/day/3
package main

import (
	"github.com/dfryer1193/AoC-2026/internal/parse"
	"github.com/dfryer1193/AoC-2026/internal/runner"
)

type point struct {
	x int
	y int
}

func main() {
	runner.Main(part1, part2)
}

func part1(input string) any {
	lines := parse.Lines(input)
	squares := 0
	for y := 0; y < len(lines)-1; y++ {
		line := lines[y]
		for x, c := range line {
			if c != '#' {
				continue
			}

			tl := point{
				x: x,
				y: y,
			}

			for i := x + 1; i < len(line); i++ {
				if line[i] != '#' {
					continue
				}

				if isSquare(lines, tl, i-x) {
					squares++
				}
			}
		}
	}

	return squares
}

func part2(input string) any {
	return nil
}

func isSquare(lines []string, topLeft point, sideLen int) bool {
	if topLeft.y+sideLen >= len(lines) {
		return false
	}

	line := lines[topLeft.y+sideLen]

	if topLeft.x+sideLen >= len(line) {
		return false
	}

	if line[topLeft.x] != '#' || line[topLeft.x+sideLen] != '#' {
		return false
	}

	return true
}
