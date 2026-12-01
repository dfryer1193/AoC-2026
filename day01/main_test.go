package main

import (
	"testing"

	"github.com/dfryer1193/AoC-2026/internal/aoctest"
)

const example = `57
57
55
57
76
78
57
45
43
78
43
76
43
78
57
45
57
76
43
43
76`

func TestPart1(t *testing.T) {
	aoctest.Check(t, part1, example, nil)
}

func TestPart2(t *testing.T) {
	aoctest.Check(t, part2, example, nil)
}
