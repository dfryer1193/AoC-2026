// https://adventofcode.com/2026/day/9
package main

import (
	"github.com/dfryer1193/AoC-2026/internal/parse"
	"github.com/dfryer1193/AoC-2026/internal/runner"
	"github.com/dfryer1193/mjolnir/utils/set"
)

var candidates set.Set[rune] = set.New('|', '-', 'F')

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
	if x == 0 && y == 0 {
		if s.grid[y][x] == '#' {
			s.solveQ.add(
				newCoord(x+1, y),
				newCoord(x, y+1),
			)
			return
		}

		s.grid[y][x] = 'F'
		s.time += 5
		s.solveQ.add(
			newCoord(x+1, y),
			newCoord(x, y+1),
		)
		return
	}

	if x == 0 && y == s.h {
		if s.grid[y][x] == '#' {
			s.solveQ.add(
				newCoord(x+1, y),
				newCoord(x, y-1),
			)
			return
		}

		s.grid[y][x] = 'L'
		s.time += 11
		s.solveQ.add(
			newCoord(x+1, y),
			newCoord(x, y-1),
		)
		return
	}

	if x == s.w && y == 0 {
		if s.grid[y][x] == '#' {
			s.solveQ.add(
				newCoord(x-1, y),
				newCoord(x, y+1),
			)
			return
		}

		s.grid[y][x] = 'F'
		s.time += 5
		s.solveQ.add(
			newCoord(x-1, y),
			newCoord(x, y+1),
		)
		return
	}

	if x == s.w && y == s.h {
		if s.grid[y][x] == '#' {
			s.solveQ.add(
				newCoord(x-1, y),
				newCoord(x, y-1),
			)
			return
		}

		s.grid[y][x] = 'F'
		s.time += 5
		s.solveQ.add(
			newCoord(x-1, y),
			newCoord(x, y-1),
		)
		return
	}

	if x == 0 && x < s.w {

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
