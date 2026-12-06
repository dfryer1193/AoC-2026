package main

import (
	"testing"

	"github.com/dfryer1193/AoC-2026/internal/aoctest"
)

const example = `[9] [*9] [/2] [1->9] [oct] [bksp]`

func TestPart1(t *testing.T) {
	aoctest.Check(t, part1, example, 4268)
}

func TestPart2(t *testing.T) {
	aoctest.Check(t, part2, example, 35332647)
}
