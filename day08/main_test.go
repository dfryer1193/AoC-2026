package main

import (
	"testing"

	"github.com/dfryer1193/AoC-2026/internal/aoctest"
)

const example = `
Seed: abcde
Password start: 60
Password length: 8
`

func TestPart1(t *testing.T) {
	aoctest.Check(t, part1, example, "dceacbed")
}

func TestPart2(t *testing.T) {
	aoctest.Check(t, part2, example, "edebcaac")
}
