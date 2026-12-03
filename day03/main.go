// https://adventofcode.com/2026/day/3
package main

import (
	"strings"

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
	squares := 0
	y := 0
	for line := range strings.Lines(input) {
		for x, c := range line {
			if c == '#' {
				tl := point{
					x: x,
					y: y,
				}

				for (i := x+1; i < len(line); i++) {
					if line[i] != '#' {
						continue
					}

					if isSquare(tl, i-x) {
						squares++
					}
				}
				// search the line for additonal #
				// for each additional #, search down l rows for # at tl, tr
			}
		}
		y++
	}
	return nil
}

func part2(input string) any {
	return nil
}
