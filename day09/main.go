// https://adventofcode.com/2026/day/9
package main

import (
	"github.com/dfryer1193/AoC-2026/internal/parse"
	"github.com/dfryer1193/AoC-2026/internal/runner"
	"github.com/dfryer1193/mjolnir/utils/set"
)

var candidates set.Set[rune] = set.New('|', '-', 'F', '7', 'J', 'L')
var upCandidates set.Set[rune] = set.New('|', 'J', 'L')
var downCandidates set.Set[rune] = set.New('|', 'F', '7')
var leftCandidates set.Set[rune] = set.New('-', 'J', '7')
var rightCandidates set.Set[rune] = set.New('-', 'F', 'L')

type coord struct {
	x int
	y int
}

func newCoord(x int, y int) *coord {
	return &coord{
		x: x,
		y: y,
	}
}

type queue struct {
	q []*coord
}

func (q *queue) add(r ...*coord) {
	q.q = append(q.q, r...)
}

func (q *queue) pop() *coord {
	head := q.q[0]
	q.q = q.q[1:]
	return head
}

type solver struct {
	time   int
	solveQ *queue
	w      int
	h      int
	grid   [][]rune
}

func (s *solver) solve() {
	s.solveNode(0, 0)
}

func (s *solver) solveNode(x int, y int) {
	if s.grid[y][x] != '.' {
		// queue unsolved neighbors
	}
	toQueue := make([]*coord, 0, 4)
	cSet := candidates.Union(set.New[rune]())
	if x == 0 || (!leftCandidates.Contains(s.grid[y][x-1])) {
		cSet = cSet.Difference(leftCandidates)
	}
	if x == s.w || !rightCandidates.Contains(s.grid[y][x+1]) {
		cSet = cSet.Difference(rightCandidates)
	}
	if y == 0 || !upCandidates.Contains(s.grid[y-1][x]) {
		cSet = cSet.Difference(upCandidates)
	}
	if y == s.h || !downCandidates.Contains(s.grid[y+1][x]) {
		cSet = cSet.Difference(downCandidates)
	}

	options := cSet.Items()
	if len(options) > 1 {
		// not enough info
		s.solveQ.add(newCoord(x, y))
	}

	if len(options) < 1 {
		// all neighbors solved, none connect
		s.grid[y][x] = '#'
	}

	s.grid[y][x] = options[0]
	switch options[0] {
		case '|'
	}
}

func newSolver() *solver {
	return &solver{}
}

func main() {
	runner.Main(part1, part2)
}

func part1(input string) any {
	s := newSolver()
	lines := parse.Lines(input)
	s.h = len(lines) - 1
	s.w = len(lines[0]) - 1

	for i, line := range lines {
		s.grid = append(s.grid, []rune(line))
	}

	s.solve()
	return s.time
}

func part2(input string) any {
	return nil
}
