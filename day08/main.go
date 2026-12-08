// https://adventofcode.com/2026/day/8
package main

import (
	"strconv"
	"strings"

	"github.com/dfryer1193/AoC-2026/internal/parse"
	"github.com/dfryer1193/AoC-2026/internal/runner"
)

func main() {
	runner.Main(part1, part2)
}

func part1(input string) any {
	lines := parse.Lines(input)
	seed := strings.Split(strings.TrimSpace(lines[0]), ": ")[1]
	start, _ := strconv.Atoi(strings.Split(strings.TrimSpace(lines[1]), ": ")[1])
	length, _ := strconv.Atoi(strings.Split(strings.TrimSpace(lines[2]), ": ")[1])

	for i := 0; len(seed) < start+length; i++ {
		sub := seed[i : i+i+1]

		for j := len(sub) - 1; j > -1; j-- {
			seed += string(sub[j])
		}
	}

	pw := seed[start-1 : start+length-1]
	return pw
}

func part2(input string) any {
	lines := parse.Lines(input)
	seed := strings.Split(strings.TrimSpace(lines[0]), ": ")[1]
	start, _ := strconv.ParseUint(strings.Split(strings.TrimSpace(lines[1]), ": ")[1], 10, 64)
	length, _ := strconv.ParseUint(strings.Split(strings.TrimSpace(lines[2]), ": ")[1], 10, 64)
	start += 100000000000000

	for i := uint64(0); len(seed) < start+length; i++ {
		sub := seed[i : i+i+1]

		for j := len(sub) - 1; j > -1; j-- {
			seed += string(sub[j])
		}
	}

	pw := seed[start-1 : start+length-1]
	return pw
}
