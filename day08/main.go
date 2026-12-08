// https://adventofcode.com/2026/day/8
package main

import (
	"math"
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

	var pwBuilder strings.Builder
	pwBuilder.Grow(int(length))
	for i := start; i < start+length; i++ {
		pwBuilder.WriteByte(letterAt(seed, i))
	}

	return pwBuilder.String()
}

func letterAt(seed string, pos uint64) byte {
	seedLen := uint64(len(seed))
	for pos > seedLen {
		n := findStep(pos, seedLen)
		k := pos - (seedLen + (n-1)*n/2)
		pos = 2*n - k
	}

	return seed[pos-1]
}

func findStep(pos uint64, seedLen uint64) uint64 {
	stepCount := uint64(math.Sqrt(float64(2 * (pos - seedLen))))
	stepCount = max(stepCount, 1)

	// find the smallest n where the (computed) length of the string is >= p
	for seedLen+stepCount*(stepCount+1)/2 < pos {
		stepCount++
	}
	for stepCount > 1 && seedLen+(stepCount-1)*stepCount/2 >= pos {
		stepCount--
	}

	return stepCount
}
