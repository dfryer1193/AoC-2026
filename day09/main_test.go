package main

import (
	"testing"

	"github.com/dfryer1193/AoC-2026/internal/aoctest"
)

const example = `
..........
.|.F..|...
..|....-..
...L.F-..J
L...#...-.
.....-...|
..7#L..|..
|.........
..||..-.-.
..........
`

func TestPart1(t *testing.T) {
	aoctest.Check(t, part1, example, 1853455)
}

func TestPart2(t *testing.T) {
	aoctest.Check(t, part2, example, 2663193)
}
