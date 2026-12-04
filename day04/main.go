// https://adventofcode.com/2026/day/4
package main

import (
	"strings"

	"github.com/dfryer1193/AoC-2026/internal/parse"
	"github.com/dfryer1193/AoC-2026/internal/runner"
)

func main() {
	runner.Main(part1, part2)
}

func part1(input string) any {
	minRequired := 0
	for _, line := range parse.Lines(input) {
		charMap := make(map[rune]any)
		for _, c := range line {
			if c != '?' && charMap[c] == nil {
				charMap[c] = struct{}{}
			}
		}

		unique := len(charMap)

		if unique <= 1 {
			minRequired += 1
			continue
		}

		done := false
		for minLen := unique; minLen <= len(line) && !done; minLen++ {
			pattern := make([]rune, minLen)
			collision := false
			for head := 0; head < len(line) && !collision; head += minLen {
				end := head + minLen
				end = min(len(line), end)

				// window over the input
				for i, c := range line[head:end] {
					// build the minimum required pattern
					if c == '?' {
						continue
					}

					if pattern[i] == 0 { // not yet filled
						pattern[i] = c
					} else if pattern[i] == c { // filled, same value
						continue
					} else { // filled, different value; collision; this pattern length doesn't work
						collision = true
						break
					}
				}
			}

			// if we get here without any collisions, this pattern length works.
			if !collision {
				minRequired += minLen
				done = true
				break
			}
		}
	}

	return minRequired
}

func part2(input string) any {
	in := strings.Join(parse.Lines(input), "")
	return part1(in)
}
