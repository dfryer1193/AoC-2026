package main

import (
	"testing"

	"github.com/dfryer1193/AoC-2026/internal/aoctest"
)

const example = `
A is at 10606,13707
B is +17,-161 from A
C is -91,+60 from D
E is at 10379,13888
G is +0,-0 from H
SHOVEL is between F and C
F is at 9960,13817
D is between E and B
`

func TestPart1(t *testing.T) {
	aoctest.Check(t, part1, example, "10185,13797")
}

func TestPart2(t *testing.T) {
	aoctest.Check(t, part2, example, nil)
}
