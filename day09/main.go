// https://adventofcode.com/2026/day/9
package main

import (
	"fmt"
	"strings"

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

func (c *coord) String() string {
	return fmt.Sprintf("(%d,%d)", c.x, c.y)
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
	if len(q.q) == 0 {
		return nil
	}
	head := q.q[0]
	q.q = q.q[1:]
	return head
}

func (q *queue) String() string {
	return fmt.Sprint(q.q)
}

type solver struct {
	solveQ *queue
	w      int
	h      int
	grid   [][]rune
}

func (s *solver) solve() {
	for n := s.solveQ.pop(); n != nil; n = s.solveQ.pop() {
		s.solveNode(n.x, n.y)
	}
}

func (s *solver) solveNode(x int, y int) {
	if s.grid[y][x] != '.' {
		s.queueUnsolvedNeighbors(x, y)
		return
	}

	mustConnectUp := false
	mustConnectRight := false
	mustConnectDown := false
	mustConnectLeft := false
	isXedge := false
	isYedge := false
	solvedNeighbors := make([]*coord, 0, 4)
	if x == 0 || x == s.w {
		isXedge = true
	}
	if y == 0 || y == s.h {
		isYedge = true
	}
	if x-1 >= 0 && s.grid[y][x-1] != '.' {
		mustConnectLeft = true
		solvedNeighbors = append(solvedNeighbors, newCoord(x-1, y))
	}
	if x+1 <= s.w && s.grid[y][x+1] != '.' {
		mustConnectRight = true
		solvedNeighbors = append(solvedNeighbors, newCoord(x+1, y))
	}
	if y-1 >= 0 && s.grid[y-1][x] != '.' {
		mustConnectUp = true
		solvedNeighbors = append(solvedNeighbors, newCoord(x, y-1))
	}
	if y+1 <= s.h && s.grid[y+1][x] != '.' {
		mustConnectDown = true
		solvedNeighbors = append(solvedNeighbors, newCoord(x, y+1))
	}

	minSolvedNeighbors := 2
	if isXedge {
		minSolvedNeighbors--
	}
	if isYedge {
		minSolvedNeighbors--
	}
	if len(solvedNeighbors) < minSolvedNeighbors {
		// Not solvable
		return
	}

	cSet := candidates.Union(set.New[rune]())
	for _, n := range solvedNeighbors {
		nVal := s.grid[n.y][n.x]
		if n.x < x && !rightCandidates.Contains(nVal) {
			cSet = cSet.Difference(leftCandidates)
			mustConnectLeft = false
			continue
		}

		if n.x > x && !leftCandidates.Contains(nVal) {
			cSet = cSet.Difference(rightCandidates)
			mustConnectRight = false
			continue
		}

		if n.y > y && !upCandidates.Contains(nVal) {
			cSet = cSet.Difference(downCandidates)
			mustConnectDown = false
			continue
		}

		if n.y < y && !downCandidates.Contains(nVal) {
			cSet = cSet.Difference(upCandidates)
			mustConnectUp = false
			continue
		}
	}
	if x == 0 {
		cSet = cSet.Difference(leftCandidates)
	} else if x == s.w {
		cSet = cSet.Difference(rightCandidates)
	}
	if y == 0 {
		cSet = cSet.Difference(upCandidates)
	} else if y == s.h {
		cSet = cSet.Difference(downCandidates)
	}

	options := cSet.Items()

	if mustConnectUp && mustConnectRight {
		options = []rune{'L'}
	} else if mustConnectUp && mustConnectDown {
		options = []rune{'|'}
	} else if mustConnectUp && mustConnectLeft {
		options = []rune{'J'}
	} else if mustConnectRight && mustConnectDown {
		options = []rune{'F'}
	} else if mustConnectRight && mustConnectLeft {
		options = []rune{'-'}
	} else if mustConnectDown && mustConnectLeft {
		options = []rune{'7'}
	}

	if len(options) > 1 {
		// not enough info
		return
	}

	if len(options) < 1 {
		// all neighbors solved, none connect
		s.grid[y][x] = '#'
		return
	}

	s.grid[y][x] = options[0]

	s.queueUnsolvedNeighbors(x, y)
}

func (s *solver) String() string {
	var outBuilder strings.Builder
	for _, row := range s.grid {
		outBuilder.WriteString(string(row))
		outBuilder.WriteRune('\n')
	}

	return outBuilder.String()
}

func (s *solver) queueUnsolvedNeighbors(x int, y int) {
	if x > 0 && s.grid[y][x-1] == '.' {
		s.solveQ.add(newCoord(x-1, y))
	}
	if x < s.w && s.grid[y][x+1] == '.' {
		s.solveQ.add(newCoord(x+1, y))
	}
	if y > 0 && s.grid[y-1][x] == '.' {
		s.solveQ.add(newCoord(x, y-1))
	}
	if y < s.h && s.grid[y+1][x] == '.' {
		s.solveQ.add(newCoord(x, y+1))
	}
}

func (s *solver) fill() {
	visited := set.New[coord]()
	n := newCoord(0, 0)

	for !visited.Contains(*n) {
		visited.Add(*n)
		if rightCandidates.Contains(s.grid[n.y][n.x]) {
			n = s.fillRight(visited, n)
			continue
		}

		if downCandidates.Contains(s.grid[n.y][n.x]) {
			n = s.fillDown(visited, n)
			continue
		}

		if leftCandidates.Contains(s.grid[n.y][n.x]) {
			n = s.fillLeft(visited, n)
			continue
		}

		if upCandidates.Contains(s.grid[n.y][n.x]) {
			n = s.fillUp(visited, n)
			continue
		}
	}
}

func (s *solver) fillRight(visited set.Set[coord], start *coord) *coord {
	for x := start.x + 1; x < len(s.grid[start.y]); x++ {
		c := s.grid[start.y][x]
		if c == '-' {
			continue
		}

		if c == '.' {
			piece := '-'
			if start.y-1 >= 0 && downCandidates.Contains(s.grid[start.y-1][x]) {
				piece = 'J'
			}
			if start.y+1 < len(s.grid) && upCandidates.Contains(s.grid[start.y+1][x]) {
				piece = '7'
			}
			s.grid[start.y][x] = piece
		}

		return newCoord(x, start.y)
	}

	// Something may have gone terribly wrong
	return start
}

func (s *solver) fillLeft(visited set.Set[coord], start *coord) *coord {
	for x := start.x - 1; x >= 0; x-- {
		c := s.grid[start.y][x]
		if c == '-' {
			continue
		}

		if c == '.' {
			s.grid[start.y][x] = '-'
		}

		return newCoord(x, start.y)
	}

	// Something may have gone terribly wrong
	return start
}

func (s *solver) fillDown(visited set.Set[coord], start *coord) *coord {
	for y := start.y + 1; y < len(s.grid); y++ {
		c := s.grid[y][start.x]
		if c == '|' {
			continue
		}

		if c == '.' {
			s.grid[y][start.x] = '-'
		}

		return newCoord(start.x, y)
	}

	// Something may have gone terribly wrong
	return start
}

func (s *solver) fillUp(visited set.Set[coord], start *coord) *coord {
	for y := start.y - 1; y >= 0; y-- {
		c := s.grid[y][start.x]
		if c == '|' {
			continue
		}

		if c == '.' {
			s.grid[y][start.x] = '-'
		}

		return newCoord(start.x, y)
	}

	// Something may have gone terribly wrong
	return start
}

func (s *solver) time() int {
	t := 0
	for i, row := range s.grid {
		for j, c := range row {
			posFactor := 1 + (1000 * j) + i
			addVal := 0

			switch c {
			case '|':
				addVal += 2
			case '-':
				addVal += 3
			case 'F':
				addVal += 5
			case '7':
				addVal += 7
			case 'L':
				addVal += 11
			case 'J':
				addVal += 13
			}

			t += (addVal * posFactor)
		}
	}
	return t
}

func newSolver() *solver {
	return &solver{
		solveQ: &queue{
			q: make([]*coord, 0),
		},
	}
}

func main() {
	runner.Main(part1, part2)
}

func part1(input string) any {
	s := newSolver()
	lines := parse.Lines(input)
	s.h = len(lines) - 1
	s.w = len(strings.TrimSpace(lines[0])) - 1

	for i, line := range lines {
		line = strings.TrimSpace(line)
		s.grid = append(s.grid, []rune(line))
		for j, c := range line {
			if c != '.' {
				s.solveQ.add(newCoord(j, i))
				continue
			}

			if (i == 0 || i == s.h) && (j == 0 || j == s.w) {
				s.solveQ.add(newCoord(j, i))
			}
		}
	}

	s.solve()
	return s.time()
}

func part2(input string) any {
	s := newSolver()
	lines := parse.Lines(input)
	s.h = len(lines) - 1
	s.w = len(strings.TrimSpace(lines[0])) - 1

	for i, line := range lines {
		line = strings.TrimSpace(line)
		s.grid = append(s.grid, []rune(line))
		for j, c := range line {
			if c != '.' {
				s.solveQ.add(newCoord(j, i))
				continue
			}

			if (i == 0 || i == s.h) && (j == 0 || j == s.w) {
				s.solveQ.add(newCoord(j, i))
			}
		}
	}

	fmt.Println(s)
	s.solve()
	fmt.Println(s)
	s.fill()
	fmt.Println(s)
	return s.time()
}
