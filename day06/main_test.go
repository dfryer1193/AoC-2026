package main

import (
	"testing"

	"github.com/dfryer1193/AoC-2026/internal/aoctest"
)

const example = `
7-8
6-9,8
1-4,6
5-7,6,2
9-2,4
3-1
8-3
`

func TestPart1(t *testing.T) {
	aoctest.Check(t, part1, example, 6)
}

func TestPart2(t *testing.T) {
	Target = 7
	Fixed = []point{
		point{id: 1, x: 11, y: 20},
		point{id: 2, x: 10, y: 22},
		point{id: 3, x: 12, y: 20},
	}
	aoctest.Check(t, part2, example, "12,22")
}
