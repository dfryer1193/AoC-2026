package main

import (
	"testing"

	"github.com/dfryer1193/AoC-2026/internal/aoctest"
)

const example = `
Room "T":

92tt9
2929t
TTt2T
ttt29
99t9t

##.##
##..#
..#..
#...#
##.##


Room "t":

t9tt9
9t2tt
t9t9t
tt22t
9tt29

##.##
##..#
..#..
#..##
##.##


Room "9":

92229
ttt9t
t2ttt
t9t29
9tt9t

##.##
###.#
..#..
#.###
##.##


Room "2":

92299
222t2
222t2
9t222
29229

##.##
#..##
..#..
##..#
##.##
`

func TestPart1(t *testing.T) {
	aoctest.Check(t, part1, example, 19472200)
}

func TestPart2(t *testing.T) {
	aoctest.Check(t, part2, example, nil)
}
