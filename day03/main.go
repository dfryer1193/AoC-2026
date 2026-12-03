// https://adventofcode.com/2026/day/3
package main

import (
	"fmt"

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

				squares += countRotatedSquares(lines, tl)
			}
		}
	}

	return squares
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

func countRotatedSquares(lines []string, topLeft point) int {
	squares := 0

	for dy := 0; dy < len(lines)-topLeft.y; dy++ {
		for dx := 1; dx < len(lines)-topLeft.x && dy <= dx && dx+dy < len(lines[dy]); dx++ {
			fmt.Println(lines[topLeft.y+dy][topLeft.x+dx-dy])    // Top right
			fmt.Println(lines[topLeft.y+dx-dy][topLeft.x-dy])    // Bottom left
			fmt.Println(lines[topLeft.y+dx+dy][topLeft.x+dx-dy]) // Bottom right

			if lines[topLeft.y+dy][topLeft.x+dx-dy] == '#' &&
				lines[topLeft.y+dx-dy][topLeft.x-dy] == '#' &&
				lines[topLeft.y+dx+dy][topLeft.x+dx-dy] == '#' {
				squares++
			}

		}
	}

	return squares
}
