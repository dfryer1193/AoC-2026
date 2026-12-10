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
	pound  int
	grid   [][]rune
	cands  map[coord]set.Set[rune] // the traces each non-obstruction tile could still be
	trail  []change                // narrowing steps, newest last, for undoing guesses

	onChain [][]bool // tiles on the chain extend is growing
	stamp   [][]int  // scratch for reachableCount: epoch in which a tile was last reached
	epoch   int
	stack   []coord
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

// joinCandidates[d] holds the traces that connect through side d.
var joinCandidates = [4]set.Set[rune]{upCandidates, rightCandidates, downCandidates, leftCandidates}

// sideOptions reports whether the neighbor of (x, y) through side d could still
// connect back to it, and whether it could still not connect back.
func (s *solver) sideOptions(x int, y int, d int) (canJoin bool, canSkip bool) {
	nx, ny := x+dirDX[d], y+dirDY[d]
	if nx < 0 || ny < 0 || nx > s.w || ny > s.h || s.grid[ny][nx] == '#' {
		return false, true
	}

	opts := s.cands[coord{nx, ny}]
	back := joinCandidates[(d+2)%4]
	return opts.Intersection(back).Len() > 0, opts.Difference(back).Len() > 0
}

// propagate narrows each tile to the traces its neighbors' remaining options
// allow, until nothing changes, then writes tiles left with a single option
// into the grid. Unlike solve, a damaged neighbor counts for something: it can
// rule out a connection if none of its own options point back. It reports false
// on a contradiction.
func (s *solver) propagate() bool {
	s.cands = make(map[coord]set.Set[rune])
	q := &queue{}
	for y, row := range s.grid {
		for x, c := range row {
			switch c {
			case '#':
				continue
			case '.':
				s.cands[coord{x, y}] = candidates.Union(set.New[rune]())
			default:
				s.cands[coord{x, y}] = set.New(c)
			}
			q.add(newCoord(x, y))
		}
	}

	if !s.settle(q) {
		return false
	}
	s.trail = nil // nothing before this point needs undoing

	for c, opts := range s.cands {
		if s.grid[c.y][c.x] == '.' && opts.Len() == 1 {
			s.grid[c.y][c.x] = opts.Items()[0]
		}
	}
	return true
}

// Directions are indexed up, right, down, left; the opposite of d is (d+2)%4.
var (
	dirDX = [4]int{0, 1, 0, -1}
	dirDY = [4]int{-1, 0, 1, 0}

	// shapeEnds maps a trace to the two directions it connects.
	shapeEnds = map[rune][2]int{
		'|': {0, 2},
		'-': {1, 3},
		'F': {1, 2},
		'7': {2, 3},
		'L': {0, 1},
		'J': {0, 3},
	}
)

// change records a tile's candidates before they were narrowed, so a failed
// guess can be undone.
type change struct {
	at  coord
	old set.Set[rune]
}

// settle works through the queue, narrowing tiles and re-queueing their
// neighbors whenever one shrinks. It reports false on a contradiction.
func (s *solver) settle(q *queue) bool {
	for n := q.pop(); n != nil; n = q.pop() {
		old := s.cands[*n]
		next := old
		for d := range 4 {
			canJoin, canSkip := s.sideOptions(n.x, n.y, d)
			if !canJoin {
				next = next.Difference(joinCandidates[d])
			}
			if !canSkip {
				next = next.Intersection(joinCandidates[d])
			}
		}
		if next.Len() == old.Len() {
			continue
		}
		if next.Len() == 0 {
			return false
		}

		s.trail = append(s.trail, change{*n, old})
		s.cands[*n] = next
		s.queueNeighbors(q, n.x, n.y)
	}
	return true
}

// queueNeighbors queues every non-obstruction neighbor of (x, y).
func (s *solver) queueNeighbors(q *queue, x int, y int) {
	for d := range 4 {
		nx, ny := x+dirDX[d], y+dirDY[d]
		if nx >= 0 && ny >= 0 && nx <= s.w && ny <= s.h && s.grid[ny][nx] != '#' {
			q.add(newCoord(nx, ny))
		}
	}
}

// undo rolls the candidates back to how they were when the trail had length mark.
func (s *solver) undo(mark int) {
	for i := len(s.trail) - 1; i >= mark; i-- {
		s.cands[s.trail[i].at] = s.trail[i].old
	}
	s.trail = s.trail[:mark]
}

// cycleLength returns the length of the loop of settled traces through the
// settled tile t, or 0 if the chain through t is open at either end. It walks
// both ways from t in lockstep, so an open chain costs only as much as the
// distance to its nearer end.
func (s *solver) cycleLength(t coord) int {
	out := shapeEnds[s.cands[t].Items()[0]]
	pos := [2]coord{t, t}
	for steps := 1; ; steps++ {
		for i := range pos {
			next := coord{pos[i].x + dirDX[out[i]], pos[i].y + dirDY[out[i]]}
			if next == t {
				return steps
			}

			opts, ok := s.cands[next]
			if !ok || opts.Len() != 1 {
				return 0
			}

			ends := shapeEnds[opts.Items()[0]]
			back := (out[i] + 2) % 4
			switch back {
			case ends[0]:
				out[i] = ends[1]
			case ends[1]:
				out[i] = ends[0]
			default:
				return 0
			}
			pos[i] = next
		}
	}
}

// closesEarly reports whether any tile settled since the trail had length mark
// now sits on a closed loop that leaves out some of the total tiles.
func (s *solver) closesEarly(mark int, total int) bool {
	for _, ch := range s.trail[mark:] {
		if s.cands[ch.at].Len() != 1 {
			continue
		}
		if n := s.cycleLength(ch.at); n != 0 && n != total {
			return true
		}
	}
	return false
}

// extend follows the chain of settled traces that begins at start, is
// currently at cur, and continues out of cur through side out. count is the
// number of tiles on the chain so far, including start and cur. At the first
// tile that is still ambiguous it guesses each candidate in turn, propagates,
// and carries on, so a wrong guess fails against the chain right away instead
// of somewhere unrelated. It reports whether the chain closes back on start
// having covered all total tiles.

func (s *solver) extend(start coord, cur coord, out int, count int, total int) (found bool) {
	var walked []coord
	defer func() {
		if !found {
			for _, c := range walked {
				s.onChain[c.y][c.x] = false
			}
		}
	}()

	for {
		next := coord{cur.x + dirDX[out], cur.y + dirDY[out]}
		if next == start {
			return count == total
		}

		opts, ok := s.cands[next]
		if !ok {
			return false
		}

		if opts.Len() > 1 {
			if s.reachableCount(next) != total-count {
				return false
			}
			for _, shape := range opts.Items() {
				mark := len(s.trail)
				s.trail = append(s.trail, change{next, opts})
				s.cands[next] = set.New(shape)

				q := &queue{}
				s.queueNeighbors(q, next.x, next.y)
				if s.settle(q) && !s.closesEarly(mark, total) && s.extend(start, cur, out, count, total) {
					return true
				}
				s.undo(mark)
			}
			return false
		}

		// next is settled; leave it through whichever end we didn't arrive by.
		ends := shapeEnds[opts.Items()[0]]
		back := (out + 2) % 4
		switch back {
		case ends[0]:
			out = ends[1]
		case ends[1]:
			out = ends[0]
		default:
			return false
		}
		cur = next
		count++
		s.onChain[cur.y][cur.x] = true
		walked = append(walked, cur)
	}
}

// reachableCount returns how many tiles can be reached from `from` without
// crossing an obstruction or the chain. The tiles still to be placed form one
// connected run, so this must equal the number of tiles left.
func (s *solver) reachableCount(from coord) int {
	s.epoch++
	s.stack = append(s.stack[:0], from)
	s.stamp[from.y][from.x] = s.epoch
	n := 0
	for len(s.stack) > 0 {
		c := s.stack[len(s.stack)-1]
		s.stack = s.stack[:len(s.stack)-1]
		n++
		for d := range 4 {
			nx, ny := c.x+dirDX[d], c.y+dirDY[d]
			if nx < 0 || ny < 0 || nx > s.w || ny > s.h {
				continue
			}
			if s.grid[ny][nx] == '#' || s.onChain[ny][nx] || s.stamp[ny][nx] == s.epoch {
				continue
			}
			s.stamp[ny][nx] = s.epoch
			s.stack = append(s.stack, coord{nx, ny})
		}
	}
	return n
}

// fill settles every remaining damaged trace so that all traces form a single
// loop and writes the result into the grid. It reports whether it could.
func (s *solver) fill() bool {
	start := coord{-1, -1}
	for y, row := range s.grid {
		for x, c := range row {
			if _, ok := shapeEnds[c]; ok && start.x < 0 {
				start = coord{x, y}
			}
		}
	}
	if start.x < 0 {
		return false
	}

	s.onChain = make([][]bool, len(s.grid))
	s.stamp = make([][]int, len(s.grid))
	for i := range s.grid {
		s.onChain[i] = make([]bool, len(s.grid[i]))
		s.stamp[i] = make([]int, len(s.grid[i]))
	}
	s.onChain[start.y][start.x] = true

	total := (s.w+1)*(s.h+1) - s.pound
	out := shapeEnds[s.grid[start.y][start.x]][0]
	if !s.extend(start, start, out, 1, total) {
		return false
	}

	for c, opts := range s.cands {
		s.grid[c.y][c.x] = opts.Items()[0]
	}
	return true
}

func getPrintTime(node *coord, c rune) int {
	posFactor := 1 + (1000 * node.x) + node.y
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

	return (addVal * posFactor)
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
				if c == '#' {
					s.pound++
				}
				s.solveQ.add(newCoord(j, i))
				continue
			}

			if (i == 0 || i == s.h) && (j == 0 || j == s.w) {
				s.solveQ.add(newCoord(j, i))
			}
		}
	}

	if !s.propagate() || !s.fill() {
		return "no single loop found"
	}
	return s.time()
}
